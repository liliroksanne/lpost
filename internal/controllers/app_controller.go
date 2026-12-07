// Package controllers exposes Wails desktop bindings and headless CLI commands for LPost.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package controllers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"lpost/internal/models"
	"lpost/internal/services"
)

// AppController binds Go domain services to the Vue 3 frontend through Wails RPC.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AppController struct {
	ctx              context.Context
	dataDir          string
	repoRoot         string
	projectService   *services.ProjectService
	apiService       *services.APIService
	flowService      *services.FlowService
	stressService    *services.StressService
	dbPromptService  *services.DBPromptService
	cloudSyncService *services.CloudSyncService
	configService    *services.ConfigService
	localeService    *services.LocaleService
	logger           *services.LoggerService
}

// NewAppController creates an AppController wired to Phase 1 through Phase 5 service layers.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewAppController(
	dataDir string,
	repoRoot string,
	projectService *services.ProjectService,
	apiService *services.APIService,
	flowService *services.FlowService,
	stressService *services.StressService,
	dbPromptService *services.DBPromptService,
	cloudSyncService *services.CloudSyncService,
	configService *services.ConfigService,
	localeService *services.LocaleService,
	logger *services.LoggerService,
) *AppController {
	return &AppController{
		dataDir:          dataDir,
		repoRoot:         repoRoot,
		projectService:   projectService,
		apiService:       apiService,
		flowService:      flowService,
		stressService:    stressService,
		dbPromptService:  dbPromptService,
		cloudSyncService: cloudSyncService,
		configService:    configService,
		localeService:    localeService,
		logger:           logger,
	}
}

// Startup stores the Wails runtime context, clamps the frameless window within screen bounds, starts background Drive sync, and ensures a default workspace exists.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) Startup(ctx context.Context) {
	a.ctx = ctx
	a.fitWindowToScreen(ctx)
	status := a.configService.GetStatus()
	_ = a.projectService.EnsureDefaultWorkspace(status.DefaultBaseURL)
	if a.cloudSyncService != nil {
		a.cloudSyncService.SetStatusCallback(func(st models.CloudDriveStatus) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "sync:status", st)
			}
		})
		a.cloudSyncService.StartBackgroundLoop(ctx)
	}
	if a.apiService != nil {
		a.apiService.SetHTTPWireLogCallback(func(entry models.HTTPWireLog) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "http:log", entry)
			}
		})
	}
	if a.logger != nil {
		a.logger.LogEvent("info", "app.startup", map[string]any{
			"version":     models.AppVersion,
			"initialized": status.Initialized,
			"locale":      a.localeService.GetLocaleInfo().Effective,
		})
	}
}

// fitWindowToScreen guarantees the custom top-right Windows controls never open off-screen under DPI scaling.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) fitWindowToScreen(ctx context.Context) {
	screens, err := wailsruntime.ScreenGetAll(ctx)
	if err != nil || len(screens) == 0 {
		wailsruntime.WindowCenter(ctx)
		return
	}
	target := screens[0]
	for _, s := range screens {
		if s.IsCurrent || s.IsPrimary {
			target = s
			break
		}
	}

	availW := target.Size.Width
	availH := target.Size.Height
	if availW <= 0 || availH <= 0 {
		wailsruntime.WindowCenter(ctx)
		return
	}

	curW, curH := wailsruntime.WindowGetSize(ctx)
	maxW := availW - 48
	maxH := availH - 72
	if maxW < 860 {
		maxW = availW
	}
	if maxH < 560 {
		maxH = availH - 40
	}

	newW := curW
	newH := curH
	if newW > maxW {
		newW = maxW
	}
	if newH > maxH {
		newH = maxH
	}
	if newW != curW || newH != curH {
		wailsruntime.WindowSetSize(ctx, newW, newH)
	}
	wailsruntime.WindowCenter(ctx)
	posX, posY := wailsruntime.WindowGetPosition(ctx)
	if posX < 0 || posY < 0 {
		if posX < 0 {
			posX = 12
		}
		if posY < 0 {
			posY = 12
		}
		wailsruntime.WindowSetPosition(ctx, posX, posY)
	}
}

// GetAppInfo returns product version, sole owner attribution, and LICENSE contents.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetAppInfo() models.AppInfo {
	licenseText := "Copyright (c) 2026 " + models.AppOwner
	if a.repoRoot != "" {
		if raw, err := os.ReadFile(filepath.Join(a.repoRoot, "LICENSE")); err == nil && len(raw) > 0 {
			licenseText = string(raw)
		}
	}
	return models.AppInfo{
		Name:        models.AppName,
		Version:     models.AppVersion,
		Owner:       models.AppOwner,
		LicenseText: licenseText,
		DataDir:     a.dataDir,
		Phase:       5,
	}
}

// GetLocaleInfo returns host OS locale detection details and effective UI language.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetLocaleInfo() models.LocaleInfo {
	return a.localeService.GetLocaleInfo()
}

// SetLanguagePreference updates the UI language preference ("auto", "en", or "es").
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SetLanguagePreference(pref string) (models.LocaleInfo, error) {
	return a.localeService.SetLanguagePreference(pref)
}

// GetBootstrapStatus returns redacted AES-encrypted configuration state.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetBootstrapStatus() models.BootstrapStatus {
	return a.configService.GetStatus()
}

// InitializeBootstrap encrypts and saves initial local user credentials, base URL, and server port.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) InitializeBootstrap(in models.BootstrapInput) (*models.BootstrapStatus, error) {
	status, err := a.configService.Initialize(in)
	if err != nil {
		return nil, err
	}
	_ = a.projectService.EnsureDefaultWorkspace(status.DefaultBaseURL)
	return status, nil
}

// ListOpenTabs returns lightweight project headers for the top tab bar without hydrating inactive tabs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListOpenTabs() ([]models.ProjectTabSummary, error) {
	return a.projectService.ListOpenTabs()
}

// ListAllProjects returns lightweight headers for all non-deleted projects (open and closed).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListAllProjects() ([]models.ProjectTabSummary, error) {
	return a.projectService.ListAllProjects()
}

// LoadProject lazily hydrates only the selected project tab and its environments from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) LoadProject(projectID string) (*models.Project, error) {
	return a.projectService.LoadProject(projectID)
}

// CreateProject creates a new name-keyed project tab with starter Base URL profiles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateProject(name, description, initialBaseURL string) (*models.Project, error) {
	if initialBaseURL == "" {
		initialBaseURL = a.configService.GetStatus().DefaultBaseURL
	}
	return a.projectService.CreateProject(name, description, initialBaseURL)
}

// RenameProject updates a project's display name and canonical name-ID safely.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) RenameProject(oldID, newName string) (*models.Project, error) {
	return a.projectService.RenameProject(oldID, newName)
}

// CloseProjectTab hides a project tab from the top bar without deleting its SQLite record.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CloseProjectTab(projectID string) error {
	return a.projectService.CloseProjectTab(projectID)
}

// DeleteProject soft-deletes a project and all its environments.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteProject(projectID string) error {
	return a.projectService.DeleteProject(projectID)
}

// SelectActiveBaseURL persists the selected saved environment and/or inline custom Base URL override.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SelectActiveBaseURL(projectID, envID, customBaseURL string) (*models.Project, error) {
	return a.projectService.SelectActiveBaseURL(projectID, envID, customBaseURL)
}

// UpsertEnvironment creates or updates a Base URL environment inside the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) UpsertEnvironment(projectID, name, baseURL string, activate bool) (*models.Project, error) {
	return a.projectService.UpsertEnvironment(projectID, name, baseURL, activate)
}

// RenameEnvironment updates an existing user-defined environment name, canonical ID, and Base URL in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) RenameEnvironment(projectID, oldEnvID, newName, newBaseURL string) (*models.Project, error) {
	return a.projectService.RenameEnvironment(projectID, oldEnvID, newName, newBaseURL)
}

// DeleteEnvironment soft-deletes an environment profile from the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteEnvironment(projectID, envID string) (*models.Project, error) {
	return a.projectService.DeleteEnvironment(projectID, envID)
}

// ListAPIs returns lightweight sidebar entries strictly for the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListAPIs(projectID string) ([]models.APISummary, error) {
	return a.apiService.ListAPIs(projectID)
}

// GetAPI hydrates a single API definition from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetAPI(projectID, apiID string) (*models.APIDefinition, error) {
	return a.apiService.GetAPI(projectID, apiID)
}

// CreateAPI creates a new API uniquely identified by normalized name inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateAPI(projectID, name, folder, method, path string) (*models.APIDefinition, error) {
	return a.apiService.CreateAPI(projectID, name, folder, method, path)
}

// SaveAPI persists edits to an API definition in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveAPI(api models.APIDefinition) (*models.APIDefinition, error) {
	return a.apiService.SaveAPI(api)
}

// DuplicateAPI clones an existing API with a -copy name-ID suffix.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DuplicateAPI(projectID, apiID string) (*models.APIDefinition, error) {
	return a.apiService.DuplicateAPI(projectID, apiID)
}

// RenameAPI updates an API's display name and canonical name-ID safely.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) RenameAPI(projectID, oldID, newName string) (*models.APIDefinition, error) {
	return a.apiService.RenameAPI(projectID, oldID, newName)
}

// DeleteAPI soft-deletes an API from the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteAPI(projectID, apiID string) error {
	return a.apiService.DeleteAPI(projectID, apiID)
}

// ExecuteAPI runs an API definition against the project's active Base URL, evaluates assertions, and records history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExecuteAPI(api models.APIDefinition, envOverride, baseURLOverride string) (*models.ExecutionRecord, error) {
	proj, err := a.projectService.LoadProject(api.ProjectID)
	if err != nil {
		return nil, err
	}
	saved, err := a.apiService.SaveAPI(api)
	if err != nil {
		return nil, err
	}
	return a.apiService.ExecuteDefinition(proj, saved, envOverride, baseURLOverride)
}

// PreviewResponseBody resolves the draft body without sending a request.
func (a *AppController) PreviewResponseBody(projectID, apiID, rawBody string) (string, error) {
	project, err := a.projectService.LoadProject(projectID)
	if err != nil {
		return "", err
	}
	return a.apiService.PreviewResponseBody(project, apiID, rawBody)
}

// ListExecutionHistory returns recent execution runs for a project (optionally filtered by apiID).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListExecutionHistory(projectID, apiID string, limit int) ([]models.ExecutionRecord, error) {
	return a.apiService.ListHistory(projectID, apiID, limit)
}

// DeleteExecutionHistory removes a single history record or clears all history for a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteExecutionHistory(projectID, recordID string) error {
	return a.apiService.DeleteHistory(projectID, recordID)
}

// ExportAPIJSON serializes a single API as lpost.api v1 JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportAPIJSON(projectID, apiID string, scrubSecrets bool) (string, error) {
	return a.apiService.ExportAPIJSON(projectID, apiID, scrubSecrets)
}

// ImportAPIJSON imports an lpost.api v1 bundle into projectID using upsert or copy mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ImportAPIJSON(projectID, rawJSON, mode string) (*models.APIImportResult, error) {
	return a.apiService.ImportAPIJSON(projectID, rawJSON, models.ImportMode(mode))
}

// ExportSchemaJSON exports an API's JSON Form Definition schema as lpost.schema v1 JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportSchemaJSON(projectID, apiID string) (string, error) {
	return a.apiService.ExportSchemaJSON(projectID, apiID)
}

// ExportRunJSON exports a single execution history snapshot as lpost.run v1 JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportRunJSON(recordID string) (string, error) {
	return a.apiService.ExportRunJSON(recordID)
}

// InferSchemaFromJSON derives SchemaFieldDef entries from a raw JSON object string.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) InferSchemaFromJSON(rawJSON string) []models.SchemaFieldDef {
	return services.InferSchemaFromJSON(rawJSON)
}

// ImportPostmanCollection converts Postman Collection v2.1 JSON into LPost name-keyed APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ImportPostmanCollection(projectID, rawJSON string) (*models.PostmanImportResult, error) {
	return a.apiService.ImportPostmanCollection(projectID, rawJSON)
}

// GetUIState returns persisted workspace UI choices (tabs, sections, selected items) from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetUIState() (string, error) {
	return a.projectService.GetUIState()
}

// SaveUIState persists workspace UI choices to SQLite so selections survive closing and reopening LPost.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveUIState(stateJSON string) error {
	return a.projectService.SaveUIState(stateJSON)
}

// ListFlows returns lightweight workflow headers strictly for the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListFlows(projectID string) ([]models.FlowSummary, error) {
	return a.flowService.ListFlows(projectID)
}

// GetFlow hydrates a single visual workflow definition from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetFlow(projectID, flowID string) (*models.FlowDefinition, error) {
	return a.flowService.GetFlow(projectID, flowID)
}

// CreateFlow creates a new visual workflow uniquely identified by canonical name-ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateFlow(projectID, name, description string) (*models.FlowDefinition, error) {
	return a.flowService.CreateFlow(projectID, name, description)
}

// SaveFlow persists workflow blocks, input params, and batch scenarios to SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveFlow(flow models.FlowDefinition) (*models.FlowDefinition, error) {
	return a.flowService.SaveFlow(flow)
}

// RenameFlow updates a workflow's display name and canonical name-ID atomically.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) RenameFlow(projectID, oldID, newName string) (*models.FlowDefinition, error) {
	return a.flowService.RenameFlow(projectID, oldID, newName)
}

// DeleteFlow soft-deletes a workflow from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteFlow(projectID, flowID string) error {
	return a.flowService.DeleteFlow(projectID, flowID)
}

// ExecuteFlow saves and runs a workflow with runtime variable and Base URL overrides without altering defaults.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExecuteFlow(
	flow models.FlowDefinition,
	envOverride string,
	baseURLOverride string,
	varOverrides map[string]string,
) (*models.FlowRunResult, error) {
	saved, err := a.flowService.SaveFlow(flow)
	if err != nil {
		return nil, err
	}
	return a.flowService.ExecuteFlow(saved.ProjectID, saved.ID, envOverride, baseURLOverride, varOverrides)
}

// ExecuteFlowBatch runs a workflow sequentially across its enabled batch scenario rows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExecuteFlowBatch(
	flow models.FlowDefinition,
	envOverride string,
	baseURLOverride string,
) (*models.FlowBatchRunResult, error) {
	saved, err := a.flowService.SaveFlow(flow)
	if err != nil {
		return nil, err
	}
	return a.flowService.ExecuteBatch(saved.ProjectID, saved.ID, envOverride, baseURLOverride, saved.BatchScenarios)
}

// TestFlowBlock runs a single API block with the current draft variables, overrides, and any preceding pool_update blocks.
// It leaves the saved flow, saved APIs, and project pools untouched.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) TestFlowBlock(flow models.FlowDefinition, blockID, envOverride, baseURLOverride string,
	varOverrides map[string]string,
) (*models.FlowRunResult, error) {
	precedingPools := make([]models.FlowBlock, 0)
	for _, block := range flow.Blocks {
		if block.ID != blockID {
			if block.Enabled && block.Type == "pool_update" {
				precedingPools = append(precedingPools, block)
			}
			continue
		}
		if block.Type != "api" {
			continue
		}
		project, err := a.projectService.LoadProject(flow.ProjectID)
		if err != nil {
			return nil, err
		}
		block.Enabled = true
		flow.Blocks = append(precedingPools, block)
		res, err := a.flowService.ExecuteFlowDefinition(project, &flow, envOverride, baseURLOverride, varOverrides, "")
		if err != nil || res == nil {
			return res, err
		}
		// Keep TestFlowBlock focused on the target API step so callers reading Steps[0] always see the tested API.
		for _, st := range res.Steps {
			if st.BlockID == blockID {
				res.Steps = []models.FlowStepTrace{st}
				break
			}
		}
		return res, nil
	}
	return nil, fmt.Errorf("API block %q not found", blockID)
}

// ExecuteFlowLive runs a saved draft and emits the state of each step as it changes.
func (a *AppController) ExecuteFlowLive(flow models.FlowDefinition, envOverride, baseURLOverride string,
	varOverrides map[string]string, requestID string,
) (*models.FlowRunResult, error) {
	saved, err := a.flowService.SaveFlow(flow)
	if err != nil {
		return nil, err
	}
	return a.flowService.ExecuteFlow(saved.ProjectID, saved.ID, envOverride, baseURLOverride, varOverrides, a.flowProgress(requestID))
}

// ExecuteFlowBatchLive reports block transitions for each enabled scenario.
func (a *AppController) ExecuteFlowBatchLive(flow models.FlowDefinition, envOverride, baseURLOverride, requestID string) (*models.FlowBatchRunResult, error) {
	saved, err := a.flowService.SaveFlow(flow)
	if err != nil {
		return nil, err
	}
	return a.flowService.ExecuteBatch(saved.ProjectID, saved.ID, envOverride, baseURLOverride, saved.BatchScenarios, a.flowProgress(requestID))
}

func (a *AppController) flowProgress(requestID string) func(models.FlowProgress) {
	return func(progress models.FlowProgress) {
		if a.ctx == nil {
			return
		}
		progress.RequestID = requestID
		wailsruntime.EventsEmit(a.ctx, "flow:progress", progress)
	}
}

// ParseBatchScenarios parses JSON or CSV scenario text into BatchScenarioRow items for UI preview/import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ParseBatchScenarios(rawText string) ([]models.BatchScenarioRow, error) {
	return services.ParseBatchScenarios(rawText)
}

// ExportFlowJSON exports a workflow as portable lpost.flow v1 JSON with optional embedded API definitions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportFlowJSON(projectID, flowID string, includeAPIs bool) (string, error) {
	return a.flowService.ExportFlowJSON(projectID, flowID, includeAPIs)
}

// ImportFlowJSON imports an lpost.flow v1 bundle into projectID using upsert or copy mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ImportFlowJSON(projectID, rawJSON, mode string) (*models.FlowImportResult, error) {
	return a.flowService.ImportFlowJSON(projectID, rawJSON, models.ImportMode(mode))
}

// GenerateDBPrompt builds a structured copy-ready AI database schema & seed prompt from APIs and raw notes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GenerateDBPrompt(req models.DBPromptRequest) (*models.DBPromptResult, error) {
	return a.dbPromptService.GeneratePrompt(req)
}

// PreviewAdvancedFieldValue generates a live sample value for an advanced schema field (random, RRN, sequential, enum).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) PreviewAdvancedFieldValue(field models.SchemaFieldDef) string {
	val, _ := services.GenerateAdvancedFieldValue(&field)
	return val
}

// CopySchemaFieldsToAPI sends one or more schema field definitions (including advanced rules) into another API in the project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CopySchemaFieldsToAPI(projectID, targetAPIID string, fields []models.SchemaFieldDef) (*models.APIDefinition, error) {
	return a.apiService.CopySchemaFieldsToAPI(projectID, targetAPIID, fields)
}

// PasteAPIDefinition creates a new API inside projectID from a copied API definition (all settings except execution history).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) PasteAPIDefinition(projectID string, source models.APIDefinition, customName string) (*models.APIDefinition, error) {
	return a.apiService.PasteAPIDefinition(projectID, source, customName)
}

// ListStressProfiles returns lightweight stress profile headers for the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListStressProfiles(projectID string) ([]models.StressProfileSummary, error) {
	return a.stressService.ListProfiles(projectID)
}

// GetStressProfile hydrates a single stress profile from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetStressProfile(projectID, profileID string) (*models.StressProfile, error) {
	return a.stressService.GetProfile(projectID, profileID)
}

// CreateStressProfile creates a new stress profile keyed by normalized name inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateStressProfile(projectID, name, targetType, targetID string) (*models.StressProfile, error) {
	return a.stressService.CreateProfile(projectID, name, targetType, targetID)
}

// SaveStressProfile persists edits to a stress profile in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveStressProfile(profile models.StressProfile) (*models.StressProfile, error) {
	return a.stressService.SaveProfile(profile)
}

// DeleteStressProfile soft-deletes a stress profile from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteStressProfile(projectID, profileID string) error {
	return a.stressService.DeleteProfile(projectID, profileID)
}

// ExecuteStress saves and runs a concurrent goroutine stress test while streaming "stress:metrics" Wails events.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExecuteStress(profile models.StressProfile) (*models.StressRunResult, error) {
	saved, err := a.stressService.SaveProfile(profile)
	if err != nil {
		return nil, err
	}
	return a.stressService.ExecuteStress(a.ctx, *saved, func(tick models.StressMetricsTick) {
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "stress:metrics", tick)
		}
	})
}

func (a *AppController) ListStressRuns(projectID, profileID string, offset int) ([]models.StressRunSummary, error) {
	return a.stressService.ListStressRuns(projectID, profileID, offset)
}

func (a *AppController) GetStressRun(projectID, runID string) (*models.StressRunResult, error) {
	return a.stressService.GetStressRun(projectID, runID)
}

func (a *AppController) ListStressExchanges(projectID, runID string, offset int) ([]models.StressExchange, error) {
	return a.stressService.ListStressExchanges(projectID, runID, offset)
}

// ExportStressRunExcelBase64 exports a persisted stress run as a native .xlsx workbook (with embedded charts) encoded in base64.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportStressRunExcelBase64(projectID, runID string) (string, error) {
	return a.stressService.ExportStressRunExcelBase64(projectID, runID)
}

// ExportStressResultExcelBase64 exports a StressRunResult as a native .xlsx workbook (with embedded charts) encoded in base64.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportStressResultExcelBase64(result models.StressRunResult) (string, error) {
	return a.stressService.ExportStressResultExcelBase64(result)
}

// ListFlowRuns returns recent persisted QA workflow run summaries for projectID (optional flowID filter).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListFlowRuns(projectID, flowID string, limit int) ([]models.FlowRunSummary, error) {
	return a.flowService.ListFlowRuns(projectID, flowID, limit)
}

// GetFlowRun hydrates a complete persisted QA workflow run by runID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetFlowRun(projectID, runID string) (*models.FlowRunResult, error) {
	return a.flowService.GetFlowRun(projectID, runID)
}

// GetFlowAnalytics returns QA workflow history KPIs and most-failing API rankings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetFlowAnalytics(projectID, flowID string) (*models.FlowHistoryAnalytics, error) {
	return a.flowService.GetFlowAnalytics(projectID, flowID)
}

// GetLatestQAAPIIssues returns APIs that failed in the latest persisted QA run of any active flow in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetLatestQAAPIIssues(projectID string) ([]models.QAAPIIssue, error) {
	return a.flowService.GetLatestQAAPIIssues(projectID)
}

// StopStressRun cancels an in-progress stress test cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) StopStressRun() bool {
	return a.stressService.StopActiveRun()
}

// ParseDevicePool parses JSON, CSV, or newline-delimited device identifiers into dataset rows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ParseDevicePool(rawText string) ([]map[string]string, error) {
	return services.ParseDevicePool(rawText)
}

// ExportStressJSON serializes a stress profile as portable lpost.stress v1 JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportStressJSON(projectID, profileID string) (string, error) {
	return a.stressService.ExportStressJSON(projectID, profileID)
}

// ImportStressJSON imports an lpost.stress v1 JSON bundle into projectID using upsert or copy mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ImportStressJSON(projectID, rawJSON, mode string) (*models.StressImportResult, error) {
	return a.stressService.ImportStressJSON(projectID, rawJSON, models.ImportMode(mode))
}

// ExportProjectJSON returns the formatted lpost.project v1 JSON string for the specified project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportProjectJSON(projectID string) (string, error) {
	return a.projectService.ExportProjectJSON(projectID)
}

// ExportProjectJSONWithOptions serializes a complete project/solution bundle into one JSON with optional secret scrubbing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ExportProjectJSONWithOptions(projectID string, scrubSecrets bool) (string, error) {
	return a.projectService.ExportProjectJSONWithOptions(projectID, scrubSecrets)
}

// ImportProjectJSON imports an lpost.project v1 bundle using either "upsert" (default) or "copy".
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ImportProjectJSON(rawJSON, mode string) (*models.ImportResult, error) {
	return a.projectService.ImportProjectJSON(rawJSON, models.ImportMode(mode))
}

// InjectProjectJSON smart-merges an lpost.project v1 solution bundle into targetProjectID without deleting existing teammate items.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) InjectProjectJSON(targetProjectID, rawJSON string) (*models.ProjectMergeResult, error) {
	return a.projectService.InjectProjectJSON(targetProjectID, rawJSON)
}

// WindowMinimize minimizes the frameless desktop window to the OS taskbar.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) WindowMinimize() {
	if a.ctx != nil {
		wailsruntime.WindowMinimise(a.ctx)
	}
}

// WindowToggleMaximize toggles between maximized and restored window states and returns the new state.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) WindowToggleMaximize() bool {
	if a.ctx == nil {
		return false
	}
	wailsruntime.WindowToggleMaximise(a.ctx)
	return wailsruntime.WindowIsMaximised(a.ctx)
}

// WindowIsMaximized reports whether the desktop window is currently maximized.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) WindowIsMaximized() bool {
	if a.ctx == nil {
		return false
	}
	return wailsruntime.WindowIsMaximised(a.ctx)
}

// WindowClose terminates the desktop application cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) WindowClose() {
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
}

// GetCloudDriveStatus returns redacted Cloud Drive backup status for the workspace header and Drive Backup modal.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetCloudDriveStatus() models.CloudDriveStatus {
	return a.cloudSyncService.GetStatus()
}

// SaveCloudDriveConfig saves provider selection, OAuth client ID/secret, and backup options encrypted locally.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveCloudDriveConfig(in models.CloudDriveConfigInput) (models.CloudDriveStatus, error) {
	return a.cloudSyncService.SaveConfig(in)
}

// LoginCloudDrive opens the user's browser for OAuth 2.0 PKCE Google Drive login and persists encrypted tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) LoginCloudDrive() (models.CloudDriveStatus, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.cloudSyncService.StartInteractiveLogin(ctx)
}

// DisconnectCloudDrive clears stored Cloud Drive OAuth tokens while keeping local SQLite data intact.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DisconnectCloudDrive() (models.CloudDriveStatus, error) {
	return a.cloudSyncService.Disconnect()
}

// ListCloudDriveFolders lists browsable folders inside parentID ("root" if empty) on the connected Cloud Drive.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ListCloudDriveFolders(parentID, search string) ([]models.CloudDriveFolder, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.cloudSyncService.ListFolders(ctx, parentID, search)
}

// CreateCloudDriveFolder creates a new backup folder under parentID on the connected Cloud Drive.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateCloudDriveFolder(parentID, name string) (*models.CloudDriveFolder, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.cloudSyncService.CreateFolder(ctx, parentID, name)
}

// SelectCloudDriveFolder saves the user-chosen Drive folder as the active workspace backup target.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SelectCloudDriveFolder(folderID, folderName, folderPath string) (models.CloudDriveStatus, error) {
	return a.cloudSyncService.SelectFolder(folderID, folderName, folderPath)
}

// SyncCloudDriveNow runs a manual Cloud Drive sync cycle ("sync", "push", or "pull").
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SyncCloudDriveNow(direction string) (*models.SyncRunResult, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.cloudSyncService.SyncNow(ctx, direction)
}

// SyncCloudDriveWithResolutions applies per-project user conflict choices ("local" | "remote" | "skip") during Cloud Drive sync.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SyncCloudDriveWithResolutions(direction string, resolutions map[string]string) (*models.SyncRunResult, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.cloudSyncService.SyncWithResolutions(ctx, direction, resolutions)
}

// ReorderAPIs persists drag-and-drop folder and sort_order changes for project APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ReorderAPIs(projectID string, items []models.APIOrderItem) ([]models.APISummary, error) {
	return a.apiService.ReorderAPIs(projectID, items)
}

// GetProjectAnalytics returns execution volume, pass/error ratio, latency percentiles, and per-API metrics for the Dashboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) GetProjectAnalytics(projectID, apiID string) (*models.DashboardAnalytics, error) {
	return a.apiService.GetProjectAnalytics(projectID, apiID)
}

// SaveProjectGlobalAuth persists project-wide API authentication settings inherited by project endpoints.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveProjectGlobalAuth(projectID string, auth models.AuthConfig) (*models.Project, error) {
	return a.projectService.SaveGlobalAuth(projectID, auth)
}

// SaveProjectVariant creates or updates a named project Variant with notes and optional API cloning from another variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveProjectVariant(
	projectID string,
	variant models.ProjectVariant,
	copyFromVariantID string,
	copyNotes bool,
) (*models.Project, error) {
	return a.projectService.SaveVariant(projectID, variant, copyFromVariantID, copyNotes)
}

// DeleteProjectVariant deletes a named variant and optionally soft-deletes or unlinks its member APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteProjectVariant(projectID, variantID string, deleteAPIs bool) (*models.Project, error) {
	return a.projectService.DeleteVariant(projectID, variantID, deleteAPIs)
}

// CopyAPIsToVariant clones selected APIs into targetVariantID (empty string = General) with unique IDs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CopyAPIsToVariant(projectID string, apiIDs []string, targetVariantID string) ([]models.APISummary, error) {
	return a.projectService.CopyAPIsToVariant(projectID, apiIDs, targetVariantID)
}

// MoveAPIsToVariant reassigns selected APIs to targetVariantID (empty string = General).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) MoveAPIsToVariant(projectID string, apiIDs []string, targetVariantID string) ([]models.APISummary, error) {
	return a.projectService.MoveAPIsToVariant(projectID, apiIDs, targetVariantID)
}

// ReorderProjectVariants persists drag-and-drop ordering of project variants in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ReorderProjectVariants(projectID string, orderedIDs []string) (*models.Project, error) {
	return a.projectService.ReorderVariants(projectID, orderedIDs)
}

// SaveVariablePool creates or updates a global or variant-local VariablePool in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SaveVariablePool(projectID string, pool models.VariablePool) (*models.Project, error) {
	return a.projectService.SaveVariablePool(projectID, pool)
}

// DeleteVariablePool soft-deletes a VariablePool from projectID without breaking APIs or QA flows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteVariablePool(projectID, poolID string) (*models.Project, error) {
	return a.projectService.DeleteVariablePool(projectID, poolID)
}

// RestoreVariablePool restores a soft-deleted VariablePool in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) RestoreVariablePool(projectID, poolID string) (*models.Project, error) {
	return a.projectService.RestoreVariablePool(projectID, poolID)
}

// ReorderFlows updates the display order of QA workflows in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ReorderFlows(projectID string, orderedIDs []string) ([]models.FlowSummary, error) {
	return a.flowService.ReorderFlows(projectID, orderedIDs)
}

// PropagateVariablePool updates a VariablePool's active value and writes it across all consuming APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) PropagateVariablePool(projectID, poolID, activeValue string) (*models.PoolPropagationResult, error) {
	return a.projectService.PropagateVariablePool(projectID, poolID, activeValue)
}

// AutoBindVariablePool converts all matching JSON/schema fields across in-scope APIs to read from poolID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) AutoBindVariablePool(projectID, poolID, fieldNamesRaw string, applyActiveValue, dryRun bool) (*models.PoolAutoBindResult, error) {
	return a.projectService.AutoBindVariablePool(projectID, poolID, fieldNamesRaw, applyActiveValue, dryRun)
}

// ClearAuthTokenCache invalidates all cached OAuth2 and JWT tokens so the next request fetches a fresh token.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) ClearAuthTokenCache() bool {
	if a.apiService != nil {
		a.apiService.ClearAuthTokenCache()
		return true
	}
	return false
}

// DeleteExecutionHistoryByScope clears execution history strictly for one API or one Variant without affecting other variants.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DeleteExecutionHistoryByScope(projectID, apiID, variantID string) error {
	return a.apiService.DeleteHistoryByScope(projectID, apiID, variantID)
}

// CreateAPIInVariant creates a new API scoped to an optional project variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateAPIInVariant(projectID, name, folder, variant, method, path string) (*models.APIDefinition, error) {
	return a.apiService.CreateAPIWithVariant(projectID, name, folder, variant, method, path)
}

// CreateFlowInVariant creates a new QA automated workflow scoped to an optional project variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateFlowInVariant(projectID, name, description, variant string) (*models.FlowDefinition, error) {
	return a.flowService.CreateFlowWithVariant(projectID, name, description, variant)
}

// CreateStressProfileInVariant creates a new concurrent stress profile scoped to an optional project variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) CreateStressProfileInVariant(projectID, name, targetType, targetID, variant string) (*models.StressProfile, error) {
	return a.stressService.CreateProfileWithVariant(projectID, name, targetType, targetID, variant)
}

// OpenExternalURL opens a safe HTTP/HTTPS documentation or cloud console URL in the user's default browser.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) OpenExternalURL(targetURL string) {
	if a.ctx != nil && targetURL != "" {
		wailsruntime.BrowserOpenURL(a.ctx, targetURL)
	}
}

// DetectDesktopCloudFolders returns auto-detected Google Drive, OneDrive, and Dropbox desktop folders.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) DetectDesktopCloudFolders() []models.DetectedCloudFolder {
	return a.cloudSyncService.DetectDesktopCloudFolders()
}

// BrowseLocalBackupFolder opens the native OS directory picker dialog for choosing a desktop cloud folder.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) BrowseLocalBackupFolder(defaultDir string) (string, error) {
	if a.ctx == nil {
		return "", nil
	}
	opts := wailsruntime.OpenDialogOptions{
		Title: "LPost // Seleccionar Carpeta de Respaldo en la Nube",
	}
	if defaultDir != "" {
		if info, err := os.Stat(defaultDir); err == nil && info.IsDir() {
			opts.DefaultDirectory = defaultDir
		}
	}
	return wailsruntime.OpenDirectoryDialog(a.ctx, opts)
}

// SelectLocalBackupFolder configures direct backup into a mounted desktop cloud folder (e.g. G:\Mi unidad\lpost).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (a *AppController) SelectLocalBackupFolder(dirPath string, autoSync, scrubSecrets bool) (models.CloudDriveStatus, error) {
	return a.cloudSyncService.SelectLocalFolder(dirPath, autoSync, scrubSecrets)
}
