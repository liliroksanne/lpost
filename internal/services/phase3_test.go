// Package services verifies Phase 3 visual workflow chaining, variable extraction, conditional branches, batch runs, lpost.flow portability, UI state, and DB prompt generation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

// TestPhase3FlowChainingConditionsBatchAndExport verifies chained API blocks, cianctel extraction/override, If/Else, batch runs, and lpost.flow import/export.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestPhase3FlowChainingConditionsBatchAndExport(t *testing.T) {
	mockClient := &http.Client{
		Transport: handlerRoundTripper{
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/v1/clientes/consulta":
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					clientID, _ := body["clientId"].(string)
					if clientID == "BAD" {
						w.WriteHeader(http.StatusNotFound)
						_, _ = w.Write([]byte(`{"error":"not found"}`))
						return
					}
					_, _ = w.Write([]byte(`{"data":{"cianctel":"CIAN-` + clientID + `"}}`))
				case "/v1/pagos/aplicar":
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					cianctel, _ := body["cianctel"].(string)
					_, _ = w.Write([]byte(`{"ok":true,"appliedFor":"` + cianctel + `"}`))
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}),
		},
	}

	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	projRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	flowRepo := repositories.NewFlowRepository(db.DB)
	logger := services.NewLoggerService(tmp)
	projSvc := services.NewProjectService(projRepo, logger)
	projSvc.AttachAPIRepository(apiRepo)
	projSvc.AttachFlowRepository(flowRepo)
	authSvc := services.NewAuthService()
	authSvc.SetHTTPClient(mockClient)
	apiSvc := services.NewAPIService(apiRepo, projRepo, projSvc, authSvc, logger)
	apiSvc.SetHTTPClient(mockClient)
	flowSvc := services.NewFlowService(flowRepo, apiRepo, projRepo, apiSvc, logger)
	dbPromptSvc := services.NewDBPromptService(apiRepo, projRepo)

	// Verify SQLite UI state persistence.
	if err := projSvc.SaveUIState(`{"activeSection":"flows","requestTab":"schema"}`); err != nil {
		t.Fatalf("SaveUIState: %v", err)
	}
	savedState, err := projSvc.GetUIState()
	if err != nil || !strings.Contains(savedState, `"activeSection":"flows"`) {
		t.Fatalf("unexpected saved UI state: %q err=%v", savedState, err)
	}

	if _, err := projSvc.CreateProject("Pagos Flujos", "", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if _, err := projSvc.UpsertEnvironment("pagos-flujos", "QA", "https://qa.local", true); err != nil {
		t.Fatalf("UpsertEnvironment: %v", err)
	}

	api1, err := apiSvc.CreateAPI("pagos-flujos", "Consulta Cliente", "Clientes", "POST", "/v1/clientes/consulta")
	if err != nil {
		t.Fatalf("CreateAPI 1: %v", err)
	}
	api1.RawBody = `{"clientId":"{{clientId}}"}`
	api1.Assertions = []models.AssertionRule{{ID: "s1", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiSvc.SaveAPI(*api1); err != nil {
		t.Fatalf("SaveAPI 1: %v", err)
	}

	api2, err := apiSvc.CreateAPI("pagos-flujos", "Aplicar Pago", "Pagos", "POST", "/v1/pagos/aplicar")
	if err != nil {
		t.Fatalf("CreateAPI 2: %v", err)
	}
	api2.RawBody = `{"cianctel":"{{cianctel}}","amount":100}`
	api2.Assertions = []models.AssertionRule{
		{ID: "s2", Type: "status", Expected: "200", Enabled: true},
		{ID: "e2", Type: "json_equals", Path: "$.ok", Expected: "true", Enabled: true},
	}
	if _, err := apiSvc.SaveAPI(*api2); err != nil {
		t.Fatalf("SaveAPI 2: %v", err)
	}

	flow, err := flowSvc.CreateFlow("pagos-flujos", "Flujo Pago Completo", "Consulta y aplica pago")
	if err != nil {
		t.Fatalf("CreateFlow: %v", err)
	}
	flow.InputParams = []models.FlowInputParam{
		{Name: "clientId", DefaultValue: "100"},
	}
	flow.Blocks = []models.FlowBlock{
		{
			ID:      "blk-1",
			Type:    "api",
			Label:   "1. Consultar Cianctel",
			Enabled: true,
			APIID:   "consulta-cliente",
			Extractors: []models.VariableExtractor{
				{VariableName: "cianctel", JSONPath: "$.data.cianctel"},
			},
		},
		{
			ID:      "blk-cond",
			Type:    "condition",
			Label:   "2. Validar status 200 y cianctel",
			Enabled: true,
			Condition: &models.ConditionSpec{
				LeftOperand: "cianctel",
				Operator:    "not_empty",
				OnTrue:      "continue",
				OnFalse:     "stop_fail",
			},
		},
		{
			ID:      "blk-2",
			Type:    "api",
			Label:   "3. Aplicar Pago",
			Enabled: true,
			APIID:   "aplicar-pago",
			BodyOverrides: map[string]string{
				"amount": "250",
			},
		},
	}
	if _, err := flowSvc.SaveFlow(*flow); err != nil {
		t.Fatalf("SaveFlow: %v", err)
	}

	// Single-parameter override run (clientId=777) without altering saved default 100.
	runRes, err := flowSvc.ExecuteFlow("pagos-flujos", "flujo-pago-completo", "", "", map[string]string{"clientId": "777"})
	if err != nil {
		t.Fatalf("ExecuteFlow: %v", err)
	}
	if !runRes.Success || runRes.FinalVariables["cianctel"] != "CIAN-777" || len(runRes.Steps) != 3 {
		t.Fatalf("unexpected flow run result: %+v", runRes)
	}

	// Batch CSV scenario execution (1 pass, 1 fail via conditional stop_fail).
	scenarios, err := services.ParseBatchScenarios("scenario,clientId\nCliente OK,500\nCliente Invalido,BAD\n")
	if err != nil || len(scenarios) != 2 {
		t.Fatalf("ParseBatchScenarios: %+v err=%v", scenarios, err)
	}
	batchRes, err := flowSvc.ExecuteBatch("pagos-flujos", "flujo-pago-completo", "", "", scenarios)
	if err != nil {
		t.Fatalf("ExecuteBatch: %v", err)
	}
	if batchRes.TotalCases != 2 || batchRes.PassedCases != 1 || batchRes.FailedCases != 1 {
		t.Fatalf("unexpected batch results: %+v", batchRes)
	}

	// Export lpost.flow with embedded APIs and import into a second project verifying API auto-upsert.
	flowJSON, err := flowSvc.ExportFlowJSON("pagos-flujos", "flujo-pago-completo", true)
	if err != nil {
		t.Fatalf("ExportFlowJSON: %v", err)
	}
	if _, err := projSvc.CreateProject("Destino Vacio", "", ""); err != nil {
		t.Fatalf("CreateProject Destino: %v", err)
	}
	impRes, err := flowSvc.ImportFlowJSON("destino-vacio", flowJSON, models.ImportModeUpsert)
	if err != nil {
		t.Fatalf("ImportFlowJSON: %v", err)
	}
	if impRes.Action != "created" || impRes.UpsertedAPICount != 2 {
		t.Fatalf("expected 2 auto-upserted APIs on flow import; got %+v", impRes)
	}

	// Generate AI Database & Seed Prompt from project APIs + raw developer notes.
	promptRes, err := dbPromptSvc.GeneratePrompt(models.DBPromptRequest{
		ProjectID:      "pagos-flujos",
		SelectedAPIIDs: []string{"consulta-cliente", "aplicar-pago"},
		RawInput:       "Extra entity: devices(deviceId, terminalCode, active)",
		Dialect:        "postgres",
		SeedFormat:     "sql",
	})
	if err != nil {
		t.Fatalf("GeneratePrompt: %v", err)
	}
	if promptRes.Dialect != "postgres" || !strings.Contains(promptRes.Prompt, "Consulta Cliente") || !strings.Contains(promptRes.Prompt, "devices") {
		t.Fatalf("unexpected db prompt result: %+v", promptRes)
	}
}

// TestPhase3AdvancedFieldGeneratorsCopyAndUnicodePersistence verifies RRN/random/sequential/enum fields, copy/paste API without history, and Unicode DB path reopen.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestPhase3AdvancedFieldGeneratorsCopyAndUnicodePersistence(t *testing.T) {
	// Verify accented directory paths persist cleanly across DB close and reopen.
	unicodeDir := filepath.Join(t.TempDir(), "LilianaRoksanneDíaz", "LPost")
	dbPath := filepath.Join(unicodeDir, "lpost.db")

	db1, err := repositories.OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("OpenDatabase (unicode): %v", err)
	}
	projRepo1 := repositories.NewProjectRepository(db1.DB)
	apiRepo1 := repositories.NewAPIRepository(db1.DB)
	logger1 := services.NewLoggerService(unicodeDir)
	projSvc1 := services.NewProjectService(projRepo1, logger1)
	authSvc1 := services.NewAuthService()
	apiSvc1 := services.NewAPIService(apiRepo1, projRepo1, projSvc1, authSvc1, logger1)

	if _, err := projSvc1.CreateProject("Bancos MX", "", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if _, err := projSvc1.UpsertEnvironment("bancos-mx", "QA Core", "https://qa.bancos.mx", true); err != nil {
		t.Fatalf("UpsertEnvironment: %v", err)
	}
	srcAPI, err := apiSvc1.CreateAPI("bancos-mx", "Autorizacion ISO", "Pagos", "POST", "/v1/iso/auth")
	if err != nil {
		t.Fatalf("CreateAPI src: %v", err)
	}
	srcAPI.Schema = []models.SchemaFieldDef{
		{
			Path:     "rrn",
			Type:     "string",
			Label:    "RRN",
			Required: true,
			Advanced: &models.SchemaFieldAdvanced{Mode: "timestamp_rrn", Length: 12, MaxDigits: 12, AutoGenerate: true},
		},
		{
			Path:     "stan",
			Type:     "string",
			Label:    "STAN",
			Required: true,
			Advanced: &models.SchemaFieldAdvanced{Mode: "sequential", Length: 6, MaxDigits: 6, SeqStart: 1, AutoGenerate: true},
		},
		{
			Path:     "currency",
			Type:     "string",
			Label:    "Moneda",
			Required: true,
			Advanced: &models.SchemaFieldAdvanced{Mode: "enum", EnumValues: []string{"MXN", "USD", "EUR"}},
		},
	}
	if _, err := apiSvc1.SaveAPI(*srcAPI); err != nil {
		t.Fatalf("SaveAPI src: %v", err)
	}

	// Verify generators produce strict length/max-digit outputs and increment sequential counter.
	rrnVal, mutated := services.GenerateAdvancedFieldValue(&srcAPI.Schema[0])
	if !mutated || len(rrnVal) != 12 {
		t.Fatalf("expected 12-digit timestamp_rrn; got %q (mutated=%v)", rrnVal, mutated)
	}
	stan1, _ := services.GenerateAdvancedFieldValue(&srcAPI.Schema[1])
	stan2, _ := services.GenerateAdvancedFieldValue(&srcAPI.Schema[1])
	if stan1 != "000001" || stan2 != "000002" {
		t.Fatalf("expected sequential 000001 -> 000002; got %q -> %q", stan1, stan2)
	}

	// Verify device_model and device_serial (with and without hyphens).
	devModelField := models.SchemaFieldDef{
		Path:     "deviceModel",
		Type:     "string",
		Advanced: &models.SchemaFieldAdvanced{Mode: "device_model", DevicePlatform: "android"},
	}
	devModelVal, _ := services.GenerateAdvancedFieldValue(&devModelField)
	if !strings.HasPrefix(devModelVal, "Android-") {
		t.Fatalf("expected Android- deviceModel; got %q", devModelVal)
	}

	serialNoHyphen := models.SchemaFieldDef{
		Path:     "serial",
		Type:     "string",
		Advanced: &models.SchemaFieldAdvanced{Mode: "device_serial", Length: 16, MaxDigits: 16, Charset: "alphanumeric", IncludeHyphens: false},
	}
	ser1, _ := services.GenerateAdvancedFieldValue(&serialNoHyphen)
	if len(ser1) != 16 || strings.Contains(ser1, "-") {
		t.Fatalf("expected 16-char serial without hyphens; got %q", ser1)
	}

	serialWithHyphen := models.SchemaFieldDef{
		Path:     "serial",
		Type:     "string",
		Advanced: &models.SchemaFieldAdvanced{Mode: "device_serial", Length: 12, MaxDigits: 12, Charset: "hex", IncludeHyphens: true, GroupSize: 4},
	}
	ser2, _ := services.GenerateAdvancedFieldValue(&serialWithHyphen)
	if len(strings.Split(ser2, "-")) != 3 {
		t.Fatalf("expected 3 hyphen-separated groups for 12-char serial; got %q", ser2)
	}

	// Verify CopySchemaFieldsToAPI and PasteAPIDefinition (without history).
	dstAPI, err := apiSvc1.CreateAPI("bancos-mx", "Reverso ISO", "Pagos", "POST", "/v1/iso/reverse")
	if err != nil {
		t.Fatalf("CreateAPI dst: %v", err)
	}
	updatedDst, err := apiSvc1.CopySchemaFieldsToAPI("bancos-mx", dstAPI.ID, srcAPI.Schema[:2])
	if err != nil || len(updatedDst.Schema) != 2 || updatedDst.Schema[0].Advanced.Mode != "timestamp_rrn" {
		t.Fatalf("unexpected CopySchemaFieldsToAPI result: %+v err=%v", updatedDst, err)
	}
	pasted, err := apiSvc1.PasteAPIDefinition("bancos-mx", *srcAPI, "Autorizacion ISO Clone")
	if err != nil || pasted.ID != "autorizacion-iso-clone" || len(pasted.Schema) != 3 {
		t.Fatalf("unexpected PasteAPIDefinition result: %+v err=%v", pasted, err)
	}

	// Close and reopen SQLite from the Unicode path to prove full persistence across restarts.
	if err := db1.Close(); err != nil {
		t.Fatalf("Close db1: %v", err)
	}
	db2, err := repositories.OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("Reopen db2: %v", err)
	}
	defer func() { _ = db2.Close() }()

	projRepo2 := repositories.NewProjectRepository(db2.DB)
	apiRepo2 := repositories.NewAPIRepository(db2.DB)
	reloadedProj, err := projRepo2.GetProjectByID("bancos-mx")
	if err != nil || len(reloadedProj.Environments) != 1 || reloadedProj.Environments[0].Name != "QA Core" {
		t.Fatalf("project/env lost after reopen: %+v err=%v", reloadedProj, err)
	}
	reloadedAPIs, err := apiRepo2.ListAPISummaries("bancos-mx")
	if err != nil || len(reloadedAPIs) != 3 {
		t.Fatalf("expected 3 APIs persisted after reopen; got %d err=%v", len(reloadedAPIs), err)
	}
}
