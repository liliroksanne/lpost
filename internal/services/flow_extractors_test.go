package services_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lpost/internal/controllers"
	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

func TestFlowResponseReferencesUseCurrentRunAndKeepBodyOverrides(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), nil)
	flowService := services.NewFlowService(flows, apis, projects, apiService, nil)
	project, err := projectService.CreateProject("Extractor flow", "", "https://qa.invalid")
	if err != nil {
		t.Fatal(err)
	}

	for _, spec := range []struct{ name, method, path, body string }{
		{"source", "GET", "/source", ""},
		{"parallel", "GET", "/parallel", ""},
		{"destination", "POST", "/destination", `{"value":{{response:source:%2Fid}},"other":"kept","quantity":1}`},
	} {
		api, err := apiService.CreateAPI(project.ID, spec.name, "", spec.method, spec.path)
		if err != nil {
			t.Fatal(err)
		}
		api.RawBody = spec.body
		if spec.name == "destination" {
			api.Assertions = []models.AssertionRule{{ID: "status", Type: "status", Expected: "200", Enabled: true}}
		}
		if _, err := apiService.SaveAPI(*api); err != nil {
			t.Fatal(err)
		}
	}

	var got map[string]any
	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			switch req.URL.Path {
			case "/source":
				_, _ = w.Write([]byte(`{"id":123}`))
			case "/parallel":
				err := apis.SaveExecutionRecord(&models.ExecutionRecord{
					ID: "parallel-source", ProjectID: project.ID, APIID: "source", EnvID: project.ActiveEnvID,
					BaseURL: "https://qa.invalid", StatusCode: 200, ResponseBody: `{"id":999}`,
					ExecutedAt: "2999-01-01T00:00:00Z",
				})
				if err != nil {
					t.Fatal(err)
				}
				_, _ = w.Write([]byte(`{}`))
			case "/destination":
				if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":"not found"}`))
			}
		},
	)}})
	flow := &models.FlowDefinition{Blocks: []models.FlowBlock{
		{ID: "a", Type: "api", APIID: "source", Enabled: true},
		{ID: "b", Type: "api", APIID: "parallel", Enabled: true},
		{ID: "c", Type: "api", APIID: "destination", Enabled: true, OncePerRun: true, BodyOverrides: map[string]string{"quantity": "2"}},
		{ID: "d", Type: "condition", Enabled: true, OncePerRun: true, Condition: &models.ConditionSpec{
			LeftOperand: "lastError", Operator: "contains", RightValue: "404", OnTrue: "jump:c", OnFalse: "continue",
		}},
	}}
	var wire []models.HTTPWireLog
	apiService.SetHTTPWireLogCallback(func(entry models.HTTPWireLog) { wire = append(wire, entry) })
	var progress []models.FlowProgress
	run, err := flowService.ExecuteFlowDefinition(project, flow, "", "", nil, "", func(update models.FlowProgress) {
		progress = append(progress, update)
	})
	if err != nil || run.Success {
		t.Fatalf("run = %+v, error = %v", run, err)
	}
	if len(progress) != 10 || progress[0].Step.Status != "running" ||
		progress[5].Step.BlockID != "c" || progress[5].Step.Status != "failed" || progress[5].Step.HTTPStatus != 404 || progress[5].RunID != run.RunID {
		t.Fatalf("unexpected live progress: %+v", progress)
	}
	if outcome := progress[7].Step; outcome.ConditionResult == nil || !*outcome.ConditionResult ||
		outcome.BranchAction != "jump:c" || progress[8].Step.SkipReason != "once" || progress[9].Step.SkipReason != "once" {
		t.Fatalf("the condition and once-per-run guard did not apply: %+v", progress)
	}
	if len(wire) != 3 || !wire[2].FromFlow || wire[2].StatusCode != 404 {
		t.Fatalf("workflow HTTP log was not tagged: %+v", wire)
	}
	destination, err := apis.GetExecutionRecord(progress[5].Step.ExecutionID)
	if err != nil || destination.APIID != "destination" || destination.ResponseBody != `{"error":"not found"}` {
		t.Fatalf("unexpected HTTP record: %+v, %v", destination, err)
	}
	if got["value"] != float64(123) || got["other"] != "kept" || got["quantity"] != float64(2) {
		t.Fatalf("unexpected destination body: %+v", got)
	}

	flow.ProjectID = project.ID
	app := controllers.NewAppController(tmp, "", projectService, apiService, flowService, nil, nil, nil, nil, nil, nil)
	single, err := app.TestFlowBlock(*flow, "a", "", "", nil)
	if err != nil || single == nil || len(single.Steps) != 1 || single.Steps[0].BlockID != "a" ||
		single.Steps[0].ExecutionID == "" || len(wire) != 4 || len(flow.Blocks) != 4 {
		t.Fatalf("single block test ran an unexpected sequence: %+v, %v", single, err)
	}
}

// TestFlowPoolUpdatePropagatesOnlyDownstreamAndPreservesSavedAPIs verifies pool_update overrides only downstream blocks without mutating SQLite APIs or pools.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestFlowPoolUpdatePropagatesOnlyDownstreamAndPreservesSavedAPIs(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), nil)
	flowService := services.NewFlowService(flows, apis, projects, apiService, nil)

	project, err := projectService.CreateProject("Pool Flow", "", "https://qa.invalid")
	if err != nil {
		t.Fatal(err)
	}
	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:        "Terminal Serial",
		Scope:       "global",
		Values:      []string{"TERM-ORIG", "TERM-DOWNSTREAM"},
		ActiveValue: "TERM-ORIG",
	})
	if err != nil {
		t.Fatal(err)
	}
	poolID := project.Pools[0].ID

	// Create an API with a pool-bound field AND a sequential field to verify neither SQLite rawBody nor pool is mutated.
	api, err := apiService.CreateAPI(project.ID, "Charge", "", "POST", "/charge")
	if err != nil {
		t.Fatal(err)
	}
	api.RawBody = `{"serial":"TERM-ORIG","seq":1}`
	api.Schema = []models.SchemaFieldDef{
		{
			Path:         "serial",
			Type:         "string",
			DefaultValue: "TERM-ORIG",
			Advanced: &models.SchemaFieldAdvanced{
				Mode:   "pool",
				PoolID: poolID,
			},
		},
		{
			Path: "seq",
			Type: "integer",
			Advanced: &models.SchemaFieldAdvanced{
				Mode:         "sequential",
				SeqStart:     1,
				SeqCurrent:   1,
				AutoGenerate: true,
			},
		},
	}
	api.Assertions = []models.AssertionRule{{ID: "status", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiService.SaveAPI(*api); err != nil {
		t.Fatal(err)
	}

	var sentSerials []string
	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			var payload map[string]any
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			sentSerials = append(sentSerials, payload["serial"].(string))
			_, _ = w.Write([]byte(`{"nextSerial":"TERM-FROM-RESP"}`))
		},
	)}})

	flow := &models.FlowDefinition{
		ProjectID: project.ID,
		Name:      "Downstream Pool Flow",
		Blocks: []models.FlowBlock{
			{
				ID:      "step-before",
				Type:    "api",
				Label:   "Before Pool Update",
				Enabled: true,
				APIID:   api.ID,
				Extractors: []models.VariableExtractor{
					{VariableName: "extractedSerial", JSONPath: "$.nextSerial"},
				},
			},
			{
				ID:        "step-pool-1",
				Type:      "pool_update",
				Label:     "Switch Serial",
				Enabled:   true,
				PoolID:    poolID,
				PoolValue: "{{extractedSerial}}",
			},
			{
				ID:      "step-after",
				Type:    "api",
				Label:   "After Pool Update",
				Enabled: true,
				APIID:   api.ID,
			},
			{
				ID:            "step-override",
				Type:          "api",
				Label:         "Explicit Override Wins",
				Enabled:       true,
				APIID:         api.ID,
				BodyOverrides: map[string]string{"serial": "TERM-EXPLICIT"},
			},
		},
	}

	run, err := flowService.ExecuteFlowDefinition(project, flow, "", "", nil, "")
	if err != nil || !run.Success {
		t.Fatalf("flow failed: run=%+v err=%v", run, err)
	}
	if len(sentSerials) != 3 {
		t.Fatalf("expected 3 HTTP calls, got %v", sentSerials)
	}
	if sentSerials[0] != "TERM-ORIG" {
		t.Fatalf("block before pool_update expected TERM-ORIG, got %q", sentSerials[0])
	}
	if sentSerials[1] != "TERM-FROM-RESP" {
		t.Fatalf("block after pool_update expected TERM-FROM-RESP, got %q", sentSerials[1])
	}
	if sentSerials[2] != "TERM-EXPLICIT" {
		t.Fatalf("explicit block override expected TERM-EXPLICIT, got %q", sentSerials[2])
	}

	// Verify saved API RawBody and project Pool ActiveValue in SQLite remain completely unchanged!
	storedAPI, err := apiService.GetAPI(project.ID, api.ID)
	if err != nil {
		t.Fatal(err)
	}
	var storedBody map[string]any
	if err := json.Unmarshal([]byte(storedAPI.RawBody), &storedBody); err != nil {
		t.Fatal(err)
	}
	if storedBody["serial"] != "TERM-ORIG" {
		t.Fatalf("saved API RawBody was mutated! expected TERM-ORIG, got %v", storedBody["serial"])
	}

	storedProject, err := projectService.LoadProject(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedProject.Pools[0].ActiveValue != "TERM-ORIG" {
		t.Fatalf("saved Project pool ActiveValue was mutated! expected TERM-ORIG, got %q", storedProject.Pools[0].ActiveValue)
	}
}

// TestFlowPoolUpdateSequentialModesAndNoAPIMutation verifies both pool_sequential and counter sequential modes advance across runs while keeping SQLite APIs untouched.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestFlowPoolUpdateSequentialModesAndNoAPIMutation(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), nil)
	flowService := services.NewFlowService(flows, apis, projects, apiService, nil)

	project, err := projectService.CreateProject("Seq Pool Flow", "", "https://qa.invalid")
	if err != nil {
		t.Fatal(err)
	}
	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:        "Serial List",
		Scope:       "global",
		Values:      []string{"S-A", "S-B"},
		ActiveValue: "S-A",
	})
	if err != nil {
		t.Fatal(err)
	}
	listPoolID := project.Pools[0].ID

	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:        "Counter Pool",
		Scope:       "global",
		Values:      []string{"C-ORIG"},
		ActiveValue: "C-ORIG",
	})
	if err != nil {
		t.Fatal(err)
	}
	counterPoolID := project.Pools[1].ID

	api, err := apiService.CreateAPI(project.ID, "Echo", "", "POST", "/echo")
	if err != nil {
		t.Fatal(err)
	}
	api.RawBody = `{"listVal":"S-STATIC","cntVal":"C-ORIG"}`
	api.Schema = []models.SchemaFieldDef{
		{Path: "listVal", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: listPoolID}},
		{Path: "cntVal", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: counterPoolID}},
	}
	api.Assertions = []models.AssertionRule{{ID: "status", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiService.SaveAPI(*api); err != nil {
		t.Fatal(err)
	}

	var sent []map[string]any
	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			var payload map[string]any
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			sent = append(sent, payload)
			_, _ = w.Write([]byte(`{"ok":true}`))
		},
	)}})

	flow, err := flowService.CreateFlow(project.ID, "Seq Flow", "")
	if err != nil {
		t.Fatal(err)
	}
	flow.Blocks = []models.FlowBlock{
		{ID: "p-list", Type: "pool_update", Label: "Next List", Enabled: true, PoolID: listPoolID, PoolMode: "pool_sequential"},
		{ID: "p-cnt", Type: "pool_update", Label: "Next Counter", Enabled: true, PoolID: counterPoolID, PoolMode: "counter", PoolSeqPrefix: "TERM-", PoolSeqStart: 1, PoolSeqDigits: 3},
		{ID: "api-1", Type: "api", Label: "Call", Enabled: true, APIID: api.ID},
	}
	if _, err := flowService.SaveFlow(*flow); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		run, err := flowService.ExecuteFlow(project.ID, flow.ID, "", "", nil)
		if err != nil || !run.Success {
			t.Fatalf("run %d failed: %+v err=%v", i, run, err)
		}
	}

	if len(sent) != 3 {
		t.Fatalf("expected 3 HTTP calls, got %d", len(sent))
	}
	expectedList := []string{"S-A", "S-B", "S-A"}
	expectedCnt := []string{"TERM-001", "TERM-002", "TERM-003"}
	for i := 0; i < 3; i++ {
		if sent[i]["listVal"] != expectedList[i] || sent[i]["cntVal"] != expectedCnt[i] {
			t.Fatalf("run %d got %+v, want list=%q cnt=%q", i, sent[i], expectedList[i], expectedCnt[i])
		}
	}

	// Saved API RawBody must stay untouched.
	storedAPI, err := apiService.GetAPI(project.ID, api.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedAPI.RawBody != `{"listVal":"S-STATIC","cntVal":"C-ORIG"}` {
		t.Fatalf("saved API RawBody was mutated: %s", storedAPI.RawBody)
	}
}

// TestVariablePoolAutoBindByFieldNameRespectsVariantScope verifies bulk conversion of matching Schema & nested RawBody JSON fields while honoring variant scope.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestVariablePoolAutoBindByFieldNameRespectsVariantScope(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	projectService.AttachAPIRepository(apis)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), nil)

	project, err := projectService.CreateProject("AutoBind Project", "", "https://qa.invalid")
	if err != nil {
		t.Fatal(err)
	}
	project, err = projectService.SaveVariant(project.ID, models.ProjectVariant{Name: "Prosa"}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	project, err = projectService.SaveVariant(project.ID, models.ProjectVariant{Name: "Openpay"}, "", false)
	if err != nil {
		t.Fatal(err)
	}

	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:         "Prosa Terminal",
		VariableName: "terminalSerialNumber",
		Scope:        "variant",
		VariantID:    "prosa",
		Values:       []string{"PROSA-999"},
		ActiveValue:  "PROSA-999",
	})
	if err != nil {
		t.Fatal(err)
	}
	poolID := project.Pools[0].ID

	// API 1 (Prosa): field declared in Schema.
	api1, err := apiService.CreateAPIWithVariant(project.ID, "Prosa Sale", "", "prosa", "POST", "/sale")
	if err != nil {
		t.Fatal(err)
	}
	api1.RawBody = `{"terminalSerialNumber":"OLD-1","amount":10}`
	api1.Schema = []models.SchemaFieldDef{{Path: "terminalSerialNumber", Type: "string", DefaultValue: "OLD-1"}}
	if _, err := apiService.SaveAPI(*api1); err != nil {
		t.Fatal(err)
	}

	// API 2 (Prosa): nested field ONLY in RawBody (not yet in Schema).
	api2, err := apiService.CreateAPIWithVariant(project.ID, "Prosa Reversal", "", "prosa", "POST", "/reversal")
	if err != nil {
		t.Fatal(err)
	}
	api2.RawBody = `{"device":{"terminalSerialNumber":"OLD-2"}}`
	if _, err := apiService.SaveAPI(*api2); err != nil {
		t.Fatal(err)
	}

	// API 3 (Openpay): same field name, different variant — MUST NOT be bound by Prosa-local pool.
	api3, err := apiService.CreateAPIWithVariant(project.ID, "Openpay Sale", "", "openpay", "POST", "/op")
	if err != nil {
		t.Fatal(err)
	}
	api3.RawBody = `{"terminalSerialNumber":"OP-STAY"}`
	if _, err := apiService.SaveAPI(*api3); err != nil {
		t.Fatal(err)
	}

	// 1. Dry-run preview must detect 2 Prosa APIs / 2 fields without mutating anything.
	preview, err := projectService.AutoBindVariablePool(project.ID, poolID, "terminalSerialNumber", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.DryRun || preview.MatchedAPICount != 2 || preview.MatchedFieldCount != 2 {
		t.Fatalf("unexpected dry-run preview: %+v", preview)
	}

	// 2. Apply auto-bind.
	res, err := projectService.AutoBindVariablePool(project.ID, poolID, "terminalSerialNumber", true, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.MatchedAPICount != 2 || res.MatchedFieldCount != 2 {
		t.Fatalf("unexpected auto-bind result: %+v", res)
	}

	got1, _ := apiService.GetAPI(project.ID, api1.ID)
	if got1.Schema[0].Advanced == nil || got1.Schema[0].Advanced.Mode != "pool" || got1.Schema[0].Advanced.PoolID != poolID {
		t.Fatalf("api1 schema was not converted to pool: %+v", got1.Schema)
	}
	got2, _ := apiService.GetAPI(project.ID, api2.ID)
	if len(got2.Schema) != 1 || got2.Schema[0].Path != "device.terminalSerialNumber" || got2.Schema[0].Advanced == nil || got2.Schema[0].Advanced.PoolID != poolID {
		t.Fatalf("api2 nested RawBody field was not auto-discovered & bound: %+v", got2.Schema)
	}
	var body2 map[string]any
	_ = json.Unmarshal([]byte(got2.RawBody), &body2)
	if dev, ok := body2["device"].(map[string]any); !ok || dev["terminalSerialNumber"] != "PROSA-999" {
		t.Fatalf("api2 active pool value was not applied: %s", got2.RawBody)
	}
	got3, _ := apiService.GetAPI(project.ID, api3.ID)
	if len(got3.Schema) != 0 || got3.RawBody != `{"terminalSerialNumber":"OP-STAY"}` {
		t.Fatalf("openpay API should not have been touched by Prosa-local pool: %+v", got3)
	}
}

// TestStressConcurrentFlowIsolationWithGenerativeAndMultiPoolUpdates verifies:
// 1. Generative Variable Pools (timestamp_rrn) produce fresh unique values.
// 2. Multi-entry PoolUpdateEntry propagates BOTH a pool AND a flow variable simultaneously.
// 3. Concurrent Stress VUs running a 2-step QA Flow each get their own isolated context so Step 1 and Step 2 inside the SAME VU share the EXACT same generated RRN & sequential serial without cross-VU leakage!
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestStressConcurrentFlowIsolationWithGenerativeAndMultiPoolUpdates(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	stresses := repositories.NewStressRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	projectService.AttachAPIRepository(apis)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), nil)
	flowService := services.NewFlowService(flows, apis, projects, apiService, nil)
	stressService := services.NewStressService(stresses, apis, flows, projects, apiService, flowService, nil)

	project, err := projectService.CreateProject("Concurrent Pool Stress", "", "https://qa.invalid")
	if err != nil {
		t.Fatal(err)
	}
	// Generative RRN pool + list Serial pool.
	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:         "RRN Pool",
		VariableName: "rrn",
		PoolType:     "generator",
		Generator: &models.SchemaFieldAdvanced{
			Mode:   "timestamp_rrn",
			Length: 12,
		},
		Scope: "global",
	})
	if err != nil {
		t.Fatal(err)
	}
	rrnPoolID := project.Pools[0].ID

	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:         "Serial Pool",
		VariableName: "serial",
		PoolType:     "list",
		Scope:        "global",
		Values:       []string{"ORIG-SERIAL"},
		ActiveValue:  "ORIG-SERIAL",
	})
	if err != nil {
		t.Fatal(err)
	}
	serialPoolID := project.Pools[1].ID

	// Two APIs in the flow that BOTH consume RRN Pool, Serial Pool, and flow variable {{tag}}.
	for _, spec := range []struct{ name, path string }{
		{"Step1", "/step1"},
		{"Step2", "/step2"},
	} {
		a, cErr := apiService.CreateAPI(project.ID, spec.name, "", "POST", spec.path)
		if cErr != nil {
			t.Fatal(cErr)
		}
		a.RawBody = `{"rrn":"","serial":"ORIG-SERIAL","tag":"{{tag}}"}`
		a.Schema = []models.SchemaFieldDef{
			{Path: "rrn", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: rrnPoolID}},
			{Path: "serial", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: serialPoolID}},
		}
		a.Assertions = []models.AssertionRule{{ID: "status", Type: "status", Expected: "200", Enabled: true}}
		if _, sErr := apiService.SaveAPI(*a); sErr != nil {
			t.Fatal(sErr)
		}
	}

	// Track requests by tag so we prove Step1 and Step2 inside each VU received identical isolated RRN & Serial!
	type pair struct{ step1, step2 map[string]any }
	seenByTag := make(map[string]*pair)
	var recMu sync.Mutex

	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			var body map[string]any
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			tag := body["tag"].(string)
			recMu.Lock()
			p, ok := seenByTag[tag]
			if !ok {
				p = &pair{}
				seenByTag[tag] = p
			}
			if req.URL.Path == "/step1" {
				p.step1 = body
			} else {
				p.step2 = body
			}
			recMu.Unlock()
			_, _ = w.Write([]byte(`{"ok":true}`))
		},
	)}})

	flow, err := flowService.CreateFlow(project.ID, "Two Step Payment", "")
	if err != nil {
		t.Fatal(err)
	}
	flow.Blocks = []models.FlowBlock{
		{
			ID:      "pool-multi",
			Type:    "pool_update",
			Label:   "Generate RRN & Tag",
			Enabled: true,
			PoolUpdates: []models.PoolUpdateEntry{
				{ID: "e1", TargetType: "pool", PoolID: rrnPoolID, Mode: "pool_generate"},
				{ID: "e2", TargetType: "variable", VariableName: "tag", Mode: "counter", SeqPrefix: "VU-TAG-", SeqStart: 1, SeqDigits: 3},
			},
		},
		{ID: "s1", Type: "api", Label: "Step 1", Enabled: true, APIID: "step1"},
		{ID: "s2", Type: "api", Label: "Step 2", Enabled: true, APIID: "step2"},
	}
	if _, err := flowService.SaveFlow(*flow); err != nil {
		t.Fatal(err)
	}

	// Stress profile propagates a sequential serial per VU into its isolated QA Flow context.
	prof, err := stressService.CreateProfile(project.ID, "Stress Two Step", "flow", flow.ID)
	if err != nil {
		t.Fatal(err)
	}
	prof.Concurrency = 5
	prof.Mode = "iterations"
	prof.TotalIterations = 12
	prof.PoolUpdates = []models.PoolUpdateEntry{
		{ID: "sp1", TargetType: "pool", PoolID: serialPoolID, Mode: "counter", SeqPrefix: "TERM-", SeqStart: 1, SeqDigits: 4},
	}
	prof, err = stressService.SaveProfile(*prof)
	if err != nil {
		t.Fatal(err)
	}

	res, err := stressService.ExecuteStress(nil, *prof, nil)
	if err != nil || res.ErrorCount != 0 || res.Completed != 12 {
		t.Fatalf("stress run failed: res=%+v err=%v", res, err)
	}

	if len(seenByTag) != 12 {
		t.Fatalf("expected 12 unique isolated VU tags, got %d", len(seenByTag))
	}
	uniqueSerials := make(map[string]bool)
	uniqueRRNs := make(map[string]bool)
	for tag, p := range seenByTag {
		if p.step1 == nil || p.step2 == nil {
			t.Fatalf("tag %s missing step1 or step2: %+v", tag, p)
		}
		// Inside the SAME VU, Step 1 and Step 2 MUST share identical RRN and identical Serial!
		if p.step1["rrn"] != p.step2["rrn"] || p.step1["rrn"] == "" {
			t.Fatalf("VU %s RRN mismatch across steps: step1=%v step2=%v", tag, p.step1["rrn"], p.step2["rrn"])
		}
		if p.step1["serial"] != p.step2["serial"] || p.step1["serial"] == "ORIG-SERIAL" {
			t.Fatalf("VU %s serial mismatch or not overridden: step1=%v step2=%v", tag, p.step1["serial"], p.step2["serial"])
		}
		uniqueSerials[p.step1["serial"].(string)] = true
		uniqueRRNs[p.step1["rrn"].(string)] = true
	}
	if len(uniqueSerials) != 12 {
		t.Fatalf("expected 12 distinct sequential serials across concurrent VUs, got %d", len(uniqueSerials))
	}
	if len(uniqueRRNs) != 12 {
		t.Fatalf("expected 12 distinct generated RRNs across concurrent VUs, got %d", len(uniqueRRNs))
	}
}

// TestVariablePoolGenerativeMinMaxLengthAndFormattedDate verifies min/max length ranges and custom date_formatted patterns in Variable Pools.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestVariablePoolGenerativeMinMaxLengthAndFormattedDate(t *testing.T) {
	// 1. Random numeric within [minLength=6, maxLength=10].
	randAdv := &models.SchemaFieldAdvanced{
		Mode:      "random_numeric",
		MinLength: 6,
		MaxLength: 10,
	}
	for i := 0; i < 20; i++ {
		val := services.GeneratePoolDynamicValue(randAdv, 0)
		if len(val) < 6 || len(val) > 10 {
			t.Fatalf("random_numeric length out of [6,10]: %q (len=%d)", val, len(val))
		}
	}

	// 2. Timestamp RRN with explicit minLength=12, maxLength=16.
	rrnAdv := &models.SchemaFieldAdvanced{
		Mode:      "timestamp_rrn",
		MinLength: 12,
		MaxLength: 16,
	}
	for i := 0; i < 10; i++ {
		val := services.GeneratePoolDynamicValue(rrnAdv, 0)
		if len(val) < 12 || len(val) > 16 {
			t.Fatalf("timestamp_rrn length out of [12,16]: %q (len=%d)", val, len(val))
		}
	}

	// 3. Formatted date (YYYY-MM-DD, YYMMDDHHmmss, UNIX) via ApplyVariablePools.
	api := &models.APIDefinition{
		RawBody: `{"isoDate":"","shortDate":"","unixTs":""}`,
		Schema: []models.SchemaFieldDef{
			{Path: "isoDate", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: "p-iso"}},
			{Path: "shortDate", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: "p-short"}},
			{Path: "unixTs", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: "p-unix"}},
		},
	}
	pools := []models.VariablePool{
		{ID: "p-iso", PoolType: "generator", Scope: "global", Generator: &models.SchemaFieldAdvanced{Mode: "date_formatted", DateFormat: "YYYY-MM-DD", UseUTC: true}},
		{ID: "p-short", PoolType: "generator", Scope: "global", Generator: &models.SchemaFieldAdvanced{Mode: "date_formatted", DateFormat: "YYMMDDHHmmss", UseUTC: true}},
		{ID: "p-unix", PoolType: "generator", Scope: "global", Generator: &models.SchemaFieldAdvanced{Mode: "date_formatted", DateFormat: "UNIX"}},
	}
	if ok := services.ApplyVariablePools(api, pools); !ok {
		t.Fatalf("expected ApplyVariablePools to inject date_formatted pool values")
	}
	var out map[string]string
	if err := json.Unmarshal([]byte(api.RawBody), &out); err != nil {
		t.Fatal(err)
	}
	if len(out["isoDate"]) != 10 || out["isoDate"][4] != '-' || out["isoDate"][7] != '-' {
		t.Fatalf("unexpected YYYY-MM-DD value: %q", out["isoDate"])
	}
	if len(out["shortDate"]) != 12 {
		t.Fatalf("unexpected YYMMDDHHmmss value: %q", out["shortDate"])
	}
	if len(out["unixTs"]) < 10 {
		t.Fatalf("unexpected UNIX timestamp value: %q", out["unixTs"])
	}
}

// TestFlowReorderDescriptionAndSoftDeletedPoolSafety verifies QA flow drag-reordering, descriptions, and non-breaking soft-deleted Variable Pools.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestFlowReorderDescriptionAndSoftDeletedPoolSafety(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), nil)
	flowService := services.NewFlowService(flows, apis, projects, apiService, nil)

	project, err := projectService.CreateProject("Reorder & SoftDelete", "", "https://qa.invalid")
	if err != nil {
		t.Fatal(err)
	}
	// 1. Create 2 flows with descriptions and reorder them.
	f1, err := flowService.CreateFlow(project.ID, "Alpha Flow", "Valida flujo alfa")
	if err != nil {
		t.Fatal(err)
	}
	f2, err := flowService.CreateFlow(project.ID, "Beta Flow", "Valida flujo beta")
	if err != nil {
		t.Fatal(err)
	}
	reordered, err := flowService.ReorderFlows(project.ID, []string{f2.ID, f1.ID})
	if err != nil || len(reordered) != 2 {
		t.Fatalf("ReorderFlows failed: %+v err=%v", reordered, err)
	}
	if reordered[0].ID != f2.ID || reordered[0].Description != "Valida flujo beta" || reordered[1].ID != f1.ID {
		t.Fatalf("unexpected reordered flows: %+v", reordered)
	}

	// 2. Soft-delete a Variable Pool referenced by BOTH an API and a QA Flow block; neither must fail!
	project, err = projectService.SaveVariablePool(project.ID, models.VariablePool{
		Name:        "Temp Serial",
		Scope:       "global",
		Values:      []string{"POOL-VAL"},
		ActiveValue: "POOL-VAL",
	})
	if err != nil {
		t.Fatal(err)
	}
	poolID := project.Pools[0].ID

	api, err := apiService.CreateAPI(project.ID, "Pay", "", "POST", "/pay")
	if err != nil {
		t.Fatal(err)
	}
	api.RawBody = `{"serial":"FALLBACK-SERIAL"}`
	api.Schema = []models.SchemaFieldDef{
		{Path: "serial", Type: "string", Advanced: &models.SchemaFieldAdvanced{Mode: "pool", PoolID: poolID}},
	}
	api.Assertions = []models.AssertionRule{{ID: "status", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiService.SaveAPI(*api); err != nil {
		t.Fatal(err)
	}

	// Soft-delete the pool.
	project, err = projectService.DeleteVariablePool(project.ID, poolID)
	if err != nil {
		t.Fatal(err)
	}
	if len(project.Pools) != 1 || project.Pools[0].DeletedAt == nil {
		t.Fatalf("expected pool to be soft-deleted with DeletedAt flag, got %+v", project.Pools)
	}

	var receivedSerial string
	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(req.Body).Decode(&body)
			receivedSerial, _ = body["serial"].(string)
			_, _ = w.Write([]byte(`{"ok":true}`))
		},
	)}})

	f1.Blocks = []models.FlowBlock{
		{
			ID:      "p-del",
			Type:    "pool_update",
			Label:   "Update Deleted Pool",
			Enabled: true,
			PoolUpdates: []models.PoolUpdateEntry{
				{ID: "e1", TargetType: "pool", PoolID: poolID, Mode: "fixed", Value: "SHOULD-SKIP"},
			},
		},
		{ID: "a1", Type: "api", Label: "Pay", Enabled: true, APIID: api.ID},
	}
	if _, err := flowService.SaveFlow(*f1); err != nil {
		t.Fatal(err)
	}

	run, err := flowService.ExecuteFlow(project.ID, f1.ID, "", "", nil)
	if err != nil || !run.Success {
		t.Fatalf("flow referencing soft-deleted pool must NOT fail: run=%+v err=%v", run, err)
	}
	if receivedSerial != "FALLBACK-SERIAL" {
		t.Fatalf("expected API to keep FALLBACK-SERIAL when pool is soft-deleted, got %q", receivedSerial)
	}

	// 3. Restore pool -> becomes active again!
	project, err = projectService.RestoreVariablePool(project.ID, poolID)
	if err != nil || project.Pools[0].DeletedAt != nil {
		t.Fatalf("RestoreVariablePool failed: %+v err=%v", project, err)
	}
}

// TestProjectFullSolutionExportAndSmartMergeInject verifies single-JSON full solution export and non-destructive merge injection into an active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestProjectFullSolutionExportAndSmartMergeInject(t *testing.T) {
	dir := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(dir, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	stressRepo := repositories.NewStressRepository(db.DB)
	logger := services.NewLoggerService(dir)
	projectService := services.NewProjectService(projects, logger)
	projectService.AttachAPIRepository(apis)
	projectService.AttachFlowRepository(flows)
	projectService.AttachStressRepository(stressRepo)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), logger)
	flowService := services.NewFlowService(flows, apis, projects, apiService, logger)
	stressService := services.NewStressService(stressRepo, apis, flows, projects, apiService, flowService, logger)

	// 1. Build Source Solution A with all configured artifacts.
	src, err := projectService.CreateProject("Team Solution", "Master team bundle", "https://dev.team.local")
	if err != nil {
		t.Fatal(err)
	}
	src, err = projectService.UpsertEnvironment(src.ID, "Prod", "https://prod.team.local", false)
	if err != nil {
		t.Fatal(err)
	}
	src.Variables = map[string]string{"sharedKey": "v2-updated", "newKey": "brand-new"}
	src.GlobalAuth = models.AuthConfig{Type: "bearer", Token: "team-secret-token"}
	if err := projects.UpsertProject(src); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariant(src.ID, models.ProjectVariant{ID: "variant-1", Name: "Variant 1", Notes: "Updated notes", Color: "#FF00AA"}, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariant(src.ID, models.ProjectVariant{ID: "variant-2", Name: "Variant 2", Color: "#00AAFF"}, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariablePool(src.ID, models.VariablePool{
		ID: "pool-shared", Name: "Shared Pool", Values: []string{"NEW-1", "NEW-2"}, ActiveValue: "NEW-1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariablePool(src.ID, models.VariablePool{
		ID: "pool-gen", Name: "Gen Pool", PoolType: "generator",
		Generator: &models.SchemaFieldAdvanced{Mode: "timestamp_rrn", MinLength: 12, MaxLength: 12},
	}); err != nil {
		t.Fatal(err)
	}

	apiShared, err := apiService.CreateAPI(src.ID, "Shared API", "Core", "POST", "/v2/shared")
	if err != nil {
		t.Fatal(err)
	}
	apiShared.Auth = models.AuthConfig{Type: "bearer", Token: "team-api-secret"}
	if _, err := apiService.SaveAPI(*apiShared); err != nil {
		t.Fatal(err)
	}
	if _, err := apiService.CreateAPI(src.ID, "New API", "Core", "GET", "/v2/new"); err != nil {
		t.Fatal(err)
	}

	flowShared, err := flowService.CreateFlow(src.ID, "Shared Flow", "Updated QA flow desc")
	if err != nil {
		t.Fatal(err)
	}
	flowShared.Blocks = []models.FlowBlock{{ID: "b1", Type: "api", Label: "Shared API", Enabled: true, APIID: apiShared.ID}}
	if _, err := flowService.SaveFlow(*flowShared); err != nil {
		t.Fatal(err)
	}
	if _, err := flowService.CreateFlow(src.ID, "New Flow", "Fresh QA flow"); err != nil {
		t.Fatal(err)
	}

	stShared, err := stressService.CreateProfile(src.ID, "Shared Stress", "flow", flowShared.ID)
	if err != nil {
		t.Fatal(err)
	}
	stShared.Concurrency = 30
	stShared.PoolUpdates = []models.PoolUpdateEntry{{ID: "pu1", TargetType: "pool", PoolID: "pool-shared", Mode: "pool_sequential"}}
	if _, err := stressService.SaveProfile(*stShared); err != nil {
		t.Fatal(err)
	}
	if _, err := stressService.CreateProfile(src.ID, "New Stress", "flow", flowShared.ID); err != nil {
		t.Fatal(err)
	}

	// Export complete solution in one JSON with scrubbed secrets.
	bundleJSON, err := projectService.ExportProjectJSONWithOptions(src.ID, true)
	if err != nil {
		t.Fatalf("ExportProjectJSONWithOptions failed: %v", err)
	}

	// 2. Build Teammate Local Project B with overlapping + unique local items.
	dst, err := projectService.CreateProject("My Local Workspace", "Local copy", "https://localhost:8080")
	if err != nil {
		t.Fatal(err)
	}
	dst, err = projectService.UpsertEnvironment(dst.ID, "Local Staging", "https://staging.me", false)
	if err != nil {
		t.Fatal(err)
	}
	dst.Variables = map[string]string{"sharedKey": "v1-old", "localOnly": "keep-me"}
	dst.GlobalAuth = models.AuthConfig{Type: "bearer", Token: "my-local-secret"}
	if err := projects.UpsertProject(dst); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariant(dst.ID, models.ProjectVariant{ID: "variant-1", Name: "Variant 1", Notes: "Old notes", Color: "#111111"}, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariant(dst.ID, models.ProjectVariant{ID: "local-var", Name: "Local Variant", Color: "#222222"}, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariablePool(dst.ID, models.VariablePool{
		ID: "pool-shared", Name: "Shared Pool", Values: []string{"OLD-1"}, ActiveValue: "OLD-1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := projectService.SaveVariablePool(dst.ID, models.VariablePool{
		ID: "local-pool", Name: "Local Pool", Values: []string{"KEEP"}, ActiveValue: "KEEP",
	}); err != nil {
		t.Fatal(err)
	}

	dstSharedAPI, err := apiService.CreateAPI(dst.ID, "Shared API", "Core", "POST", "/v1/old")
	if err != nil {
		t.Fatal(err)
	}
	dstSharedAPI.Auth = models.AuthConfig{Type: "bearer", Token: "my-local-api-secret"}
	if _, err := apiService.SaveAPI(*dstSharedAPI); err != nil {
		t.Fatal(err)
	}
	if _, err := apiService.CreateAPI(dst.ID, "Local Extra API", "Local", "GET", "/local"); err != nil {
		t.Fatal(err)
	}
	if _, err := flowService.CreateFlow(dst.ID, "Shared Flow", "Old desc"); err != nil {
		t.Fatal(err)
	}
	if _, err := flowService.CreateFlow(dst.ID, "Local Extra Flow", "Keep flow"); err != nil {
		t.Fatal(err)
	}
	if _, err := stressService.CreateProfile(dst.ID, "Shared Stress", "flow", "shared-flow"); err != nil {
		t.Fatal(err)
	}
	if _, err := stressService.CreateProfile(dst.ID, "Local Extra Stress", "flow", "local-extra-flow"); err != nil {
		t.Fatal(err)
	}

	// 3. Inject Solution A into Teammate Local Project B.
	mergeRes, err := projectService.InjectProjectJSON(dst.ID, bundleJSON)
	if err != nil {
		t.Fatalf("InjectProjectJSON failed: %v", err)
	}

	if mergeRes.APIsAdded != 1 || mergeRes.APIsUpdated != 1 {
		t.Fatalf("expected APIs +1/u1, got +%d/u%d", mergeRes.APIsAdded, mergeRes.APIsUpdated)
	}
	if mergeRes.FlowsAdded != 1 || mergeRes.FlowsUpdated != 1 {
		t.Fatalf("expected Flows +1/u1, got +%d/u%d", mergeRes.FlowsAdded, mergeRes.FlowsUpdated)
	}
	if mergeRes.StressAdded != 1 || mergeRes.StressUpdated != 1 {
		t.Fatalf("expected Stress +1/u1, got +%d/u%d", mergeRes.StressAdded, mergeRes.StressUpdated)
	}
	if mergeRes.PoolsAdded != 1 || mergeRes.PoolsUpdated != 1 {
		t.Fatalf("expected Pools +1/u1, got +%d/u%d", mergeRes.PoolsAdded, mergeRes.PoolsUpdated)
	}
	if mergeRes.VariantsAdded != 1 || mergeRes.VariantsUpdated != 1 {
		t.Fatalf("expected Variants +1/u1, got +%d/u%d", mergeRes.VariantsAdded, mergeRes.VariantsUpdated)
	}
	if mergeRes.VariablesAdded != 1 || mergeRes.VariablesUpdated != 1 {
		t.Fatalf("expected Variables +1/u1, got +%d/u%d", mergeRes.VariablesAdded, mergeRes.VariablesUpdated)
	}

	// Verify local data preserved & scrubbed secrets did not erase local credentials.
	if mergeRes.Project.Variables["localOnly"] != "keep-me" || mergeRes.Project.Variables["sharedKey"] != "v2-updated" || mergeRes.Project.Variables["newKey"] != "brand-new" {
		t.Fatalf("unexpected merged variables: %+v", mergeRes.Project.Variables)
	}
	if mergeRes.Project.GlobalAuth.Token != "my-local-secret" {
		t.Fatalf("expected scrubbed bundle to preserve local GlobalAuth token, got %q", mergeRes.Project.GlobalAuth.Token)
	}
	if len(mergeRes.Project.Pools) != 3 {
		t.Fatalf("expected 3 pools (local-pool + pool-shared + pool-gen), got %d", len(mergeRes.Project.Pools))
	}
	if len(mergeRes.Project.Variants) != 3 {
		t.Fatalf("expected 3 variants (local-var + v1 + v2), got %d", len(mergeRes.Project.Variants))
	}

	allAPIs, err := apis.ListAllAPIs(dst.ID)
	if err != nil || len(allAPIs) != 3 {
		t.Fatalf("expected 3 APIs preserved/merged, got %d (err=%v)", len(allAPIs), err)
	}
	updatedSharedAPI, err := apis.GetAPI(dst.ID, apiShared.ID)
	if err != nil || updatedSharedAPI.Path != "/v2/shared" || updatedSharedAPI.Auth.Token != "my-local-api-secret" {
		t.Fatalf("expected shared API updated with preserved local token, got %+v err=%v", updatedSharedAPI, err)
	}
	allFlows, err := flows.ListAllFlows(dst.ID)
	if err != nil || len(allFlows) != 3 {
		t.Fatalf("expected 3 Flows preserved/merged, got %d (err=%v)", len(allFlows), err)
	}
	allStress, err := stressRepo.ListAllStressProfiles(dst.ID)
	if err != nil || len(allStress) != 3 {
		t.Fatalf("expected 3 Stress profiles preserved/merged, got %d (err=%v)", len(allStress), err)
	}
	updatedStress, err := stressRepo.GetStressProfile(dst.ID, stShared.ID)
	if err != nil || updatedStress.Concurrency != 30 || len(updatedStress.PoolUpdates) != 1 {
		t.Fatalf("expected shared stress profile updated with concurrency=30 & PoolUpdates, got %+v err=%v", updatedStress, err)
	}
}

// TestEMVApprovedSaleTLVAndProgrammableJSGenerator verifies EMV BER-TLV approved sale tags and sandboxed JS crypto/EMV generation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestEMVApprovedSaleTLVAndProgrammableJSGenerator(t *testing.T) {
	// 1. Native Go EMV TLV approved sale generator.
	emvField := &models.SchemaFieldDef{
		Path:  "emvData",
		Label: "EMV Sale",
		Type:  "string",
		Advanced: &models.SchemaFieldAdvanced{
			Mode:        "emv_tlv",
			EMVAmount:   "250.75",
			EMVCurrency: "0484",
			EMVCountry:  "0484",
			EMVAID:      "A0000000031010",
			EMVCVM:      "420300",
		},
	}
	tlvHex, _ := services.GenerateAdvancedFieldValue(emvField)
	if len(tlvHex) < 160 {
		t.Fatalf("expected full EMV BER-TLV hex payload, got len=%d (%q)", len(tlvHex), tlvHex)
	}
	requiredTags := []string{
		"9F2608",
		"9F270180",
		"9F10",
		"9F3704",
		"9F3602",
		"9505",
		"9A03",
		"9C0100",
		"9F0206000000025075",
		"5F2A020484",
		"82021980",
		"9F1A020484",
		"9F3303E0F8C8",
		"9F3403420300",
		"9F350122",
		"9F1E08",
		"8407A0000000031010",
		"9F4104",
		"5F340101",
	}
	for _, needle := range requiredTags {
		if !strings.Contains(tlvHex, needle) {
			t.Fatalf("expected EMV TLV to contain %q, got %q", needle, tlvHex)
		}
	}

	// 2. Programmable JavaScript generator with EMV + AES-256 encryption + HMAC helpers.
	jsField := &models.SchemaFieldDef{
		Path:  "encryptedEmv",
		Label: "JS Encrypted EMV",
		Type:  "string",
		Advanced: &models.SchemaFieldAdvanced{
			Mode:      "js_script",
			EMVAmount: "99.50",
			Script: `
				const raw = lpost.emv({ amount: ctx.amount, extraTags: { 'DF01': lpost.hexEncode('OK') } });
				const key = '0123456789ABCDEF0123456789ABCDEF';
				const iv  = '1234567890ABCDEF';
				const enc = lpost.aesEncrypt(raw, key, iv, 'aes-256-cbc', 'base64');
				const dec = lpost.aesDecrypt(enc, key, iv, 'aes-256-cbc', 'base64');
				const sig = lpost.hmacSha256('secret', dec).slice(0, 12);
				return dec.includes('9F0206000000009950') && dec.includes('DF01024F4B') ? (sig + ':' + enc.slice(0, 16)) : 'MISMATCH';
			`,
		},
	}
	jsVal, _ := services.GenerateAdvancedFieldValue(jsField)
	if strings.HasPrefix(jsVal, "[JS ERROR]") || jsVal == "MISMATCH" || !strings.Contains(jsVal, ":") {
		t.Fatalf("expected valid JS encrypted EMV output, got %q", jsVal)
	}
}

// TestQAFlowRunHistoryPersistenceAndMostFailingAPIsAnalytics verifies flow_runs persistence, last-run summaries, and most-failing API ranking.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestQAFlowRunHistoryPersistenceAndMostFailingAPIsAnalytics(t *testing.T) {
	dir := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(dir, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	flows := repositories.NewFlowRepository(db.DB)
	logger := services.NewLoggerService(dir)
	projectService := services.NewProjectService(projects, logger)
	apiService := services.NewAPIService(apis, projects, projectService, services.NewAuthService(), logger)
	flowService := services.NewFlowService(flows, apis, projects, apiService, logger)

	proj, err := projectService.CreateProject("QA Analytics", "", "http://qa.local")
	if err != nil {
		t.Fatal(err)
	}
	apiAuth, err := apiService.CreateAPI(proj.ID, "Auth API", "", "POST", "/auth")
	if err != nil {
		t.Fatal(err)
	}
	apiAuth.Assertions = []models.AssertionRule{{ID: "s1", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiService.SaveAPI(*apiAuth); err != nil {
		t.Fatal(err)
	}

	apiPay, err := apiService.CreateAPI(proj.ID, "Pay API", "", "POST", "/pay")
	if err != nil {
		t.Fatal(err)
	}
	apiPay.Assertions = []models.AssertionRule{{ID: "s2", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiService.SaveAPI(*apiPay); err != nil {
		t.Fatal(err)
	}

	fl, err := flowService.CreateFlow(proj.ID, "Sale QA Flow", "Tests auth then pay")
	if err != nil {
		t.Fatal(err)
	}
	fl.Blocks = []models.FlowBlock{
		{ID: "b-auth", Type: "api", Label: "Auth API", Enabled: true, APIID: apiAuth.ID},
		{ID: "b-pay", Type: "api", Label: "Pay API", Enabled: true, APIID: apiPay.ID},
	}
	if _, err := flowService.SaveFlow(*fl); err != nil {
		t.Fatal(err)
	}

	var payCalls int32
	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			if strings.HasSuffix(req.URL.Path, "/pay") {
				n := atomic.AddInt32(&payCalls, 1)
				if n >= 2 {
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"error":"gateway timeout"}`))
					return
				}
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		},
	)}})

	// Run 1: Pass, Run 2: Pay fails, Run 3: Pay fails.
	for i := 0; i < 3; i++ {
		if _, err := flowService.ExecuteFlow(proj.ID, fl.ID, "", "", nil); err != nil {
			t.Fatalf("ExecuteFlow #%d error: %v", i, err)
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Verify FlowSummary carries persisted last-run status & timestamp.
	summaries, err := flowService.ListFlows(proj.ID)
	if err != nil || len(summaries) != 1 {
		t.Fatalf("ListFlows failed: %+v err=%v", summaries, err)
	}
	if summaries[0].LastRunSuccess == nil || *summaries[0].LastRunSuccess != false || summaries[0].LastRunAt == "" {
		t.Fatalf("expected persisted failed last run on FlowSummary, got %+v", summaries[0])
	}

	// Verify analytics ranks Pay API #1 most-failing API.
	analytics, err := flowService.GetFlowAnalytics(proj.ID, fl.ID)
	if err != nil {
		t.Fatalf("GetFlowAnalytics failed: %v", err)
	}
	if analytics.TotalRuns != 3 || analytics.PassedRuns != 1 || analytics.FailedRuns != 2 {
		t.Fatalf("unexpected analytics totals: %+v", analytics)
	}
	if len(analytics.FailingAPIs) < 2 || analytics.FailingAPIs[0].APIID != apiPay.ID || analytics.FailingAPIs[0].FailedCalls != 2 {
		t.Fatalf("expected %q to rank #1 with 2 failures, got %+v", apiPay.ID, analytics.FailingAPIs)
	}
	if len(analytics.RecentRuns) != 3 {
		t.Fatalf("expected 3 recent runs, got %d", len(analytics.RecentRuns))
	}
	hydratedRun, err := flowService.GetFlowRun(proj.ID, analytics.RecentRuns[0].RunID)
	if err != nil || len(hydratedRun.Steps) != 2 {
		t.Fatalf("GetFlowRun hydration failed: %+v err=%v", hydratedRun, err)
	}

	// Verify GetLatestQAAPIIssues flags Pay API with provider 5xx classification.
	issues, err := flowService.GetLatestQAAPIIssues(proj.ID)
	if err != nil || len(issues) != 1 {
		t.Fatalf("expected 1 active QA API issue, got %+v err=%v", issues, err)
	}
	if issues[0].APIID != apiPay.ID || issues[0].Source != "provider" || issues[0].ReasonCode != "http_5xx_provider" || issues[0].HTTPStatus != 500 {
		t.Fatalf("unexpected QA issue diagnosis: %+v", issues[0])
	}

	// Once a new run passes, the warning clears automatically!
	apiService.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, req *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		},
	)}})
	time.Sleep(5 * time.Millisecond)
	if _, err := flowService.ExecuteFlow(proj.ID, fl.ID, "", "", nil); err != nil {
		t.Fatal(err)
	}
	clearedIssues, err := flowService.GetLatestQAAPIIssues(proj.ID)
	if err != nil || len(clearedIssues) != 0 {
		t.Fatalf("expected QA issues to clear after passing run, got %+v err=%v", clearedIssues, err)
	}
}

// TestStressExcelExportProducesValidWorkbookWithCharts verifies the native .xlsx stress report contains sheets and embedded OOXML charts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestStressExcelExportProducesValidWorkbookWithCharts(t *testing.T) {
	cpu1, cpu2 := 24.5, 48.2
	report := &models.StressRunResult{
		RunID:        "run-xl-1",
		ProjectID:    "proj-1",
		ProfileID:    "prof-1",
		ProfileName:  "POS Sale Stress",
		TargetType:   "flow",
		TargetID:     "sale-flow",
		BaseURL:      "https://qa.pos.local",
		Concurrency:  20,
		PeakInFlight: 18,
		ElapsedMs:    12400,
		Completed:    120,
		SuccessCount: 118,
		ErrorCount:   2,
		RPS:          9.68,
		MinLatencyMs: 42,
		AvgLatencyMs: 135.4,
		P95LatencyMs: 280.0,
		P99LatencyMs: 410.0,
		MaxLatencyMs: 520,
		StatusCounts: map[string]int{"200": 118, "500": 2},
		ErrorBreakdown: map[string]int{
			"HTTP 500 gateway busy": 2,
		},
		Timeline: []models.StressMetricsTick{
			{ElapsedMs: 1000, Completed: 20, InFlight: 12, RPS: 20, P95LatencyMs: 120, P99LatencyMs: 180, Local: &models.StressLocalMetrics{CPUPercent: &cpu1, RAMUsedBytes: 256 * 1024 * 1024}},
			{ElapsedMs: 2000, Completed: 55, InFlight: 18, RPS: 35, P95LatencyMs: 240, P99LatencyMs: 390, Local: &models.StressLocalMetrics{CPUPercent: &cpu2, RAMUsedBytes: 312 * 1024 * 1024}},
		},
		ExecutedAt: time.Now().UTC().Format(time.RFC3339),
	}
	exchanges := []models.StressExchange{
		{Iteration: 1, Step: 1, Method: "POST", URL: "https://qa.pos.local/sale", Status: 200, LatencyMs: 110, ResponsePreview: `{"approved":true}`},
	}

	raw, err := services.BuildStressExcelBytes(report, exchanges)
	if err != nil {
		t.Fatalf("BuildStressExcelBytes failed: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("generated .xlsx is not a valid zip archive: %v", err)
	}
	found := make(map[string]bool, len(zr.File))
	for _, f := range zr.File {
		found[f.Name] = true
	}
	requiredParts := []string{
		"[Content_Types].xml",
		"xl/workbook.xml",
		"xl/styles.xml",
		"xl/worksheets/sheet1.xml",
		"xl/worksheets/sheet2.xml",
		"xl/worksheets/sheet3.xml",
		"xl/drawings/drawing1.xml",
		"xl/drawings/drawing2.xml",
		"xl/charts/chart1.xml",
		"xl/charts/chart2.xml",
		"xl/charts/chart3.xml",
	}
	for _, part := range requiredParts {
		if !found[part] {
			t.Fatalf("expected .xlsx workbook to include %q, found parts: %+v", part, found)
		}
	}
}
