package services_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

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
		{ID: "c", Type: "api", APIID: "destination", Enabled: true, BodyOverrides: map[string]string{"quantity": "2"}},
	}}
	var progress []models.FlowProgress
	run, err := flowService.ExecuteFlowDefinition(project, flow, "", "", nil, "", func(update models.FlowProgress) {
		progress = append(progress, update)
	})
	if err != nil || run.Success {
		t.Fatalf("run = %+v, error = %v", run, err)
	}
	if len(progress) != 6 || progress[0].Step.Status != "running" ||
		progress[5].Step.BlockID != "c" || progress[5].Step.Status != "failed" || progress[5].Step.HTTPStatus != 404 || progress[5].RunID != run.RunID {
		t.Fatalf("unexpected live progress: %+v", progress)
	}
	destination, err := apis.GetExecutionRecord(progress[5].Step.ExecutionID)
	if err != nil || destination.APIID != "destination" || destination.ResponseBody != `{"error":"not found"}` {
		t.Fatalf("unexpected HTTP record: %+v, %v", destination, err)
	}
	if got["value"] != float64(123) || got["other"] != "kept" || got["quantity"] != float64(2) {
		t.Fatalf("unexpected destination body: %+v", got)
	}
}
