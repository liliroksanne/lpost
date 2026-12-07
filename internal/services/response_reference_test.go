package services_test

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

func TestResponseReferencesReadLatestSourceInEnvironment(t *testing.T) {
	db, err := repositories.OpenDatabase(filepath.Join(t.TempDir(), "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	projectRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	service := services.NewAPIService(apiRepo, projectRepo, nil, services.NewAuthService(), nil)
	project, err := services.NewProjectService(projectRepo, nil).CreateProject("Demo", "", "")
	if err != nil {
		t.Fatal(err)
	}
	source := &models.APIDefinition{ID: "source", ProjectID: project.ID, Method: "GET", Path: "/source"}
	shared := `{{response:source:%2Fdata%2F0%2Fx~1y}}`
	previous := `{{response:_self:%2Fnext}}`
	target := &models.APIDefinition{
		ID: "target", ProjectID: project.ID, Method: "POST", Path: "/target",
		Headers:     []models.KeyValueItem{{Key: "X-Source", Value: shared, Enabled: true}},
		QueryParams: []models.KeyValueItem{{Key: "previous", Value: previous, Enabled: false}},
		RawBody:     `{"message":"` + shared + `","id":{{response:source:%2Fid}}}`,
	}

	baseURL := "https://test.invalid"
	sourceBody := `{"data":[{"x/y":"first"}],"id":1}`
	var sent []string
	service.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{handler: http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/source" {
				_, _ = io.WriteString(w, sourceBody)
				return
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			sent = append(sent, r.Header.Get("X-Source")+"|"+r.URL.Query().Get("previous")+"|"+string(body))
			_, _ = io.WriteString(w, `{"next":"from-target"}`)
		},
	)}})
	run := func(api *models.APIDefinition) {
		t.Helper()
		if _, err := service.ExecuteDefinition(project, api, "", baseURL); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := service.ExecuteDefinition(project, target, "", baseURL); err == nil {
		t.Fatal("request should require a source response")
	}
	run(source)
	project.CustomBaseURL = baseURL
	preview, err := service.PreviewResponseBody(project, target.ID, target.RawBody)
	if err != nil || preview != `{"message":"first","id":1}` || len(sent) != 0 {
		t.Fatalf("preview = %q, error = %v, requests sent = %d", preview, err, len(sent))
	}
	project.CustomBaseURL = "https://other.invalid"
	if _, err := service.PreviewResponseBody(project, target.ID, target.RawBody); err == nil {
		t.Fatal("preview should require a response in the active environment")
	}
	project.CustomBaseURL = baseURL
	run(target)
	if _, err := service.ExecuteDefinition(project, target, "", "https://other.invalid"); err == nil {
		t.Fatal("request should not reuse responses from another base URL")
	}

	sourceBody = `{"data":[{"x/y":"next \"quoted\""}],"id":9007199254740993}`
	run(source)
	target.QueryParams[0].Enabled = true
	run(target)
	if len(sent) != 2 || sent[0] != "first||"+`{"message":"first","id":1}` ||
		sent[1] != `next "quoted"|from-target|{"message":"next \"quoted\"","id":9007199254740993}` {
		t.Fatalf("requests did not use the expected response values: %q", sent)
	}
	if target.Headers[0].Value != shared || !strings.Contains(target.RawBody, shared) {
		t.Fatal("executing a request modified its saved reference template")
	}

	sourceBody = `{"data":[]}`
	run(source)
	if _, err := service.ExecuteDefinition(project, target, "", baseURL); err == nil || len(sent) != 2 {
		t.Fatal("missing response fields must stop the request")
	}
}
