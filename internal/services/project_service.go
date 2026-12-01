// Package services coordinates project tabs, lazy loading, base URL environments, and JSON upsert portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
)

// ProjectService enforces name-based natural IDs, lazy hydration, environment profiles, and lpost.project portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectService struct {
	repo       *repositories.ProjectRepository
	apiRepo    *repositories.APIRepository
	flowRepo   *repositories.FlowRepository
	stressRepo *repositories.StressRepository
	logger     *LoggerService
}

// NewProjectService constructs a ProjectService using the SQLite project repository and structured logger.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewProjectService(repo *repositories.ProjectRepository, logger *LoggerService) *ProjectService {
	return &ProjectService{
		repo:   repo,
		logger: logger,
	}
}

// AttachAPIRepository enables full project bundle export/import including project-scoped APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) AttachAPIRepository(apiRepo *repositories.APIRepository) {
	s.apiRepo = apiRepo
}

// AttachFlowRepository enables full project bundle export/import including project-scoped visual workflows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) AttachFlowRepository(flowRepo *repositories.FlowRepository) {
	s.flowRepo = flowRepo
}

// AttachStressRepository enables full project bundle export/import including stress profiles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) AttachStressRepository(stressRepo *repositories.StressRepository) {
	s.stressRepo = stressRepo
}

// GetUIState reads the persisted workspace UI selection state JSON from SQLite app_settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) GetUIState() (string, error) {
	val, ok, err := s.repo.GetSetting("ui.workspace_state")
	if err != nil {
		return "{}", err
	}
	if !ok || strings.TrimSpace(val) == "" {
		return "{}", nil
	}
	return val, nil
}

// SaveUIState persists the user's active tab, section, and editor choices in SQLite app_settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) SaveUIState(stateJSON string) error {
	trimmed := strings.TrimSpace(stateJSON)
	if trimmed == "" {
		trimmed = "{}"
	}
	return s.repo.SetSetting("ui.workspace_state", trimmed)
}

// EnsureDefaultWorkspace seeds an initial project tab on a fresh database using defaultBaseURL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) EnsureDefaultWorkspace(defaultBaseURL string) error {
	tabs, err := s.repo.ListTabSummaries(true)
	if err != nil {
		return err
	}
	if len(tabs) > 0 {
		return nil
	}

	if strings.TrimSpace(defaultBaseURL) == "" {
		defaultBaseURL = "http://localhost:8080"
	}
	_, err = s.CreateProject("Default Workspace", "Initial local-first API workspace", defaultBaseURL)
	return err
}

// ListOpenTabs returns lightweight tab metadata without loading inactive project bodies or environments.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ListOpenTabs() ([]models.ProjectTabSummary, error) {
	return s.repo.ListTabSummaries(false)
}

// ListAllProjects returns lightweight summaries for both open and closed projects.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ListAllProjects() ([]models.ProjectTabSummary, error) {
	return s.repo.ListTabSummaries(true)
}

// LoadProject hydrates a single active project tab from SQLite on demand.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) LoadProject(projectID string) (*models.Project, error) {
	canonicalID := models.SlugifyName(projectID)
	if canonicalID == "" {
		return nil, errors.New("project id is required")
	}
	project, err := s.repo.GetProjectByID(canonicalID)
	if err != nil {
		return nil, err
	}
	if !project.IsOpen {
		_ = s.repo.SetProjectOpenState(canonicalID, true)
		project.IsOpen = true
	}
	if s.logger != nil {
		s.logger.LogEvent("info", "project.lazy_load", map[string]any{
			"projectId": project.ID,
			"envCount":  len(project.Environments),
		})
	}
	return project, nil
}

// CreateProject creates a new project keyed by its normalized name without injecting fake placeholder URLs.
// When initialBaseURL is provided, a single user-editable starter environment is persisted to SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) CreateProject(name, description, initialBaseURL string) (*models.Project, error) {
	cleanName := strings.TrimSpace(name)
	canonicalID := models.SlugifyName(cleanName)
	if canonicalID == "" {
		return nil, errors.New("project name must contain alphanumeric characters")
	}

	exists, err := s.repo.ProjectExists(canonicalID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("project %q (%s) already exists", cleanName, canonicalID)
	}

	sortOrder, err := s.repo.NextProjectSortOrder()
	if err != nil {
		return nil, err
	}

	envs := make([]models.ProjectEnvironment, 0, 1)
	activeEnvID := ""
	if trimmedURL := strings.TrimSpace(initialBaseURL); trimmedURL != "" {
		activeEnvID = "local"
		envs = append(envs, models.ProjectEnvironment{
			ID:        "local",
			ProjectID: canonicalID,
			Name:      "Local",
			BaseURL:   trimmedURL,
			Variables: map[string]string{},
			IsDefault: true,
			SortOrder: 0,
		})
	}

	project := &models.Project{
		ID:           canonicalID,
		Name:         cleanName,
		Description:  strings.TrimSpace(description),
		ActiveEnvID:  activeEnvID,
		Variables:    map[string]string{},
		SortOrder:    sortOrder,
		IsOpen:       true,
		Environments: envs,
	}

	if err := s.repo.UpsertProject(project); err != nil {
		return nil, err
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "project.create", map[string]any{
			"projectId": project.ID,
			"name":      project.Name,
		})
	}
	return s.repo.GetProjectByID(project.ID)
}

// RenameProject updates a project's display name and canonical name-ID safely with cascade.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) RenameProject(oldID, newName string) (*models.Project, error) {
	oldCanonical := models.SlugifyName(oldID)
	cleanNewName := strings.TrimSpace(newName)
	newCanonical := models.SlugifyName(cleanNewName)
	if oldCanonical == "" || newCanonical == "" {
		return nil, errors.New("valid source id and target project name are required")
	}

	if err := s.repo.RenameProject(oldCanonical, newCanonical, cleanNewName); err != nil {
		return nil, err
	}
	if s.logger != nil {
		s.logger.LogEvent("info", "project.rename", map[string]any{
			"oldId": oldCanonical,
			"newId": newCanonical,
			"name":  cleanNewName,
		})
	}
	return s.repo.GetProjectByID(newCanonical)
}

// CloseProjectTab hides a project tab from the top bar while keeping its SQLite state intact.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) CloseProjectTab(projectID string) error {
	canonical := models.SlugifyName(projectID)
	if canonical == "" {
		return errors.New("project id is required")
	}
	return s.repo.SetProjectOpenState(canonical, false)
}

// DeleteProject soft-deletes a project and all scoped environments.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) DeleteProject(projectID string) error {
	canonical := models.SlugifyName(projectID)
	if canonical == "" {
		return errors.New("project id is required")
	}
	return s.repo.SoftDeleteProject(canonical)
}

// SelectActiveBaseURL sets the active environment ID and/or inline custom Base URL for a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) SelectActiveBaseURL(projectID, envID, customBaseURL string) (*models.Project, error) {
	canonical := models.SlugifyName(projectID)
	if canonical == "" {
		return nil, errors.New("project id is required")
	}

	cleanCustom := strings.TrimSpace(customBaseURL)
	cleanEnvID := models.SlugifyName(envID)
	if err := s.repo.UpdateActiveBaseURL(canonical, cleanEnvID, cleanCustom); err != nil {
		return nil, err
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "project.select_base_url", map[string]any{
			"projectId":     canonical,
			"activeEnvId":   cleanEnvID,
			"customBaseUrl": cleanCustom,
		})
	}
	return s.repo.GetProjectByID(canonical)
}

// UpsertEnvironment creates or updates a named Base URL profile within a project and optionally activates it.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) UpsertEnvironment(projectID, name, baseURL string, activate bool) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	cleanName := strings.TrimSpace(name)
	envCanonical := models.SlugifyName(cleanName)
	cleanURL := strings.TrimSpace(baseURL)

	if projCanonical == "" || envCanonical == "" {
		return nil, errors.New("project id and environment name are required")
	}
	if cleanURL == "" {
		return nil, errors.New("base url is required")
	}

	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}

	sortOrder := len(project.Environments)
	isDefault := len(project.Environments) == 0
	for _, existing := range project.Environments {
		if existing.ID == envCanonical {
			sortOrder = existing.SortOrder
			isDefault = existing.IsDefault
			break
		}
	}

	env := &models.ProjectEnvironment{
		ID:        envCanonical,
		ProjectID: projCanonical,
		Name:      cleanName,
		BaseURL:   cleanURL,
		Variables: map[string]string{},
		IsDefault: isDefault,
		SortOrder: sortOrder,
	}
	if err := s.repo.UpsertEnvironment(env); err != nil {
		return nil, err
	}

	if activate {
		if err := s.repo.UpdateActiveBaseURL(projCanonical, envCanonical, ""); err != nil {
			return nil, err
		}
	}

	return s.repo.GetProjectByID(projCanonical)
}

// RenameEnvironment updates an existing environment's user-defined name, canonical ID, and Base URL in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) RenameEnvironment(projectID, oldEnvID, newName, newBaseURL string) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	oldCanonical := models.SlugifyName(oldEnvID)
	cleanName := strings.TrimSpace(newName)
	newCanonical := models.SlugifyName(cleanName)
	cleanURL := strings.TrimSpace(newBaseURL)

	if projCanonical == "" || oldCanonical == "" || newCanonical == "" {
		return nil, errors.New("project id, existing environment id, and new environment name are required")
	}
	if cleanURL == "" {
		return nil, errors.New("base url is required")
	}

	if err := s.repo.RenameEnvironment(projCanonical, oldCanonical, newCanonical, cleanName, cleanURL); err != nil {
		return nil, err
	}
	return s.repo.GetProjectByID(projCanonical)
}

// DeleteEnvironment removes a base URL profile and reassigns activeEnvID if the deleted one was active.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) DeleteEnvironment(projectID, envID string) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	envCanonical := models.SlugifyName(envID)
	if projCanonical == "" || envCanonical == "" {
		return nil, errors.New("project id and environment id are required")
	}

	if err := s.repo.DeleteEnvironment(projCanonical, envCanonical); err != nil {
		return nil, err
	}

	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}
	if project.ActiveEnvID == envCanonical {
		nextEnvID := ""
		if len(project.Environments) > 0 {
			nextEnvID = project.Environments[0].ID
		}
		_ = s.repo.UpdateActiveBaseURL(projCanonical, nextEnvID, project.CustomBaseURL)
		return s.repo.GetProjectByID(projCanonical)
	}
	return project, nil
}

// ResolveEffectiveBaseURL computes the live base URL from inline override or active environment profile.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ResolveEffectiveBaseURL(project *models.Project) string {
	if project == nil {
		return ""
	}
	if trimmed := strings.TrimSpace(project.CustomBaseURL); trimmed != "" {
		return trimmed
	}
	for _, env := range project.Environments {
		if env.ID == project.ActiveEnvID {
			return env.BaseURL
		}
	}
	if len(project.Environments) > 0 {
		return project.Environments[0].BaseURL
	}
	return ""
}

// SaveGlobalAuth persists project-wide API authentication inherited automatically by project endpoints.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) SaveGlobalAuth(projectID string, auth models.AuthConfig) (*models.Project, error) {
	canonical := models.SlugifyName(projectID)
	if canonical == "" {
		return nil, errors.New("project id is required")
	}
	if strings.TrimSpace(auth.Type) == "" {
		auth.Type = "none"
	}
	if err := s.repo.UpdateGlobalAuth(canonical, auth); err != nil {
		return nil, err
	}
	return s.repo.GetProjectByID(canonical)
}

// ExportProjectJSON serializes a project into the portable lpost.project v1 JSON contract.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ExportProjectJSON(projectID string) (string, error) {
	return s.ExportProjectJSONWithOptions(projectID, false)
}

// ExportProjectJSONWithOptions serializes a project bundle with optional auth secret redaction for Cloud Drive backups.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ExportProjectJSONWithOptions(projectID string, scrubSecrets bool) (string, error) {
	canonical := models.SlugifyName(projectID)
	project, err := s.repo.GetProjectByID(canonical)
	if err != nil {
		return "", err
	}

	envs := make([]models.EnvironmentExportPayload, 0, len(project.Environments))
	for _, env := range project.Environments {
		envs = append(envs, models.EnvironmentExportPayload{
			ID:        env.ID,
			Name:      env.Name,
			BaseURL:   env.BaseURL,
			Variables: env.Variables,
			IsDefault: env.IsDefault,
		})
	}

	var apis []models.APIDefinition
	if s.apiRepo != nil {
		if list, listErr := s.apiRepo.ListAllAPIs(project.ID); listErr == nil {
			apis = list
			if scrubSecrets {
				for i := range apis {
					apis[i].Auth = scrubAuthSecrets(apis[i].Auth)
				}
			}
		}
	}
	var flows []models.FlowDefinition
	if s.flowRepo != nil {
		if list, listErr := s.flowRepo.ListAllFlows(project.ID); listErr == nil {
			flows = list
		}
	}
	var stressProfiles []models.StressProfile
	if s.stressRepo != nil {
		if list, listErr := s.stressRepo.ListAllStressProfiles(project.ID); listErr == nil {
			stressProfiles = list
		}
	}

	globalAuth := project.GlobalAuth
	if scrubSecrets {
		globalAuth = scrubAuthSecrets(globalAuth)
	}

	bundle := models.ProjectExportBundle{
		Kind:          models.KindProject,
		SchemaVersion: models.SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		Project: models.ProjectExportPayload{
			ID:             project.ID,
			Name:           project.Name,
			Description:    project.Description,
			ActiveEnvID:    project.ActiveEnvID,
			CustomBaseURL:  project.CustomBaseURL,
			Variables:      project.Variables,
			GlobalAuth:     globalAuth,
			Environments:   envs,
			APIs:           apis,
			Flows:          flows,
			StressProfiles: stressProfiles,
		},
	}

	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal lpost.project export: %w", err)
	}
	return string(raw), nil
}

// ImportProjectJSON validates an lpost.project v1 bundle and applies name-based upsert or copy import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ImportProjectJSON(rawJSON string, mode models.ImportMode) (*models.ImportResult, error) {
	if mode == "" {
		mode = models.ImportModeUpsert
	}

	var bundle models.ProjectExportBundle
	if err := json.Unmarshal([]byte(rawJSON), &bundle); err != nil {
		if s.logger != nil {
			s.logger.WriteFailureSnapshot("project.import", "", "", err, map[string]any{"mode": string(mode)})
		}
		return nil, fmt.Errorf("parse lpost.project json: %w", err)
	}

	if bundle.Kind != models.KindProject {
		return nil, fmt.Errorf("unsupported bundle kind %q: expected %q", bundle.Kind, models.KindProject)
	}
	if bundle.SchemaVersion != models.SchemaVersion {
		return nil, fmt.Errorf("unsupported schemaVersion %d: expected %d", bundle.SchemaVersion, models.SchemaVersion)
	}

	projectName := strings.TrimSpace(bundle.Project.Name)
	if projectName == "" {
		projectName = strings.TrimSpace(bundle.Project.ID)
	}
	canonicalID := models.SlugifyName(projectName)
	if canonicalID == "" {
		return nil, errors.New("imported project must have a valid name or id")
	}

	exists, err := s.repo.ProjectExists(canonicalID)
	if err != nil {
		return nil, err
	}

	action := "created"
	if exists {
		if mode == models.ImportModeCopy {
			canonicalID, projectName, err = s.allocateCopyName(canonicalID, projectName)
			if err != nil {
				return nil, err
			}
			action = "copied"
		} else {
			action = "updated"
		}
	}

	sortOrder, err := s.repo.NextProjectSortOrder()
	if err != nil {
		return nil, err
	}
	if action == "updated" {
		if existing, gErr := s.repo.GetProjectByID(canonicalID); gErr == nil {
			sortOrder = existing.SortOrder
		}
	}

	envs := make([]models.ProjectEnvironment, 0, len(bundle.Project.Environments))
	for idx, e := range bundle.Project.Environments {
		eName := strings.TrimSpace(e.Name)
		if eName == "" {
			eName = strings.TrimSpace(e.ID)
		}
		eID := models.SlugifyName(eName)
		if eID == "" {
			continue
		}
		envs = append(envs, models.ProjectEnvironment{
			ID:        eID,
			ProjectID: canonicalID,
			Name:      eName,
			BaseURL:   strings.TrimSpace(e.BaseURL),
			Variables: e.Variables,
			IsDefault: e.IsDefault,
			SortOrder: idx,
		})
	}

	activeEnvID := models.SlugifyName(bundle.Project.ActiveEnvID)
	if activeEnvID == "" && len(envs) > 0 {
		activeEnvID = envs[0].ID
	}

	target := &models.Project{
		ID:            canonicalID,
		Name:          projectName,
		Description:   strings.TrimSpace(bundle.Project.Description),
		ActiveEnvID:   activeEnvID,
		CustomBaseURL: strings.TrimSpace(bundle.Project.CustomBaseURL),
		Variables:     bundle.Project.Variables,
		GlobalAuth:    bundle.Project.GlobalAuth,
		SortOrder:     sortOrder,
		IsOpen:        true,
		Environments:  envs,
	}

	if err := s.repo.UpsertProject(target); err != nil {
		return nil, err
	}

	if s.apiRepo != nil && len(bundle.Project.APIs) > 0 {
		for idx, bundledAPI := range bundle.Project.APIs {
			apiCopy := bundledAPI
			apiCopy.ProjectID = canonicalID
			if apiCopy.ID == "" {
				apiCopy.ID = models.SlugifyName(apiCopy.Name)
			}
			if apiCopy.ID == "" {
				continue
			}
			apiCopy.SortOrder = idx
			if err := s.apiRepo.UpsertAPI(&apiCopy); err != nil {
				return nil, err
			}
		}
	}
	if s.flowRepo != nil && len(bundle.Project.Flows) > 0 {
		for _, bundledFlow := range bundle.Project.Flows {
			flowCopy := bundledFlow
			flowCopy.ProjectID = canonicalID
			if flowCopy.ID == "" {
				flowCopy.ID = models.SlugifyName(flowCopy.Name)
			}
			if flowCopy.ID == "" {
				continue
			}
			if err := s.flowRepo.UpsertFlow(&flowCopy); err != nil {
				return nil, err
			}
		}
	}
	if s.stressRepo != nil && len(bundle.Project.StressProfiles) > 0 {
		for _, bundledStress := range bundle.Project.StressProfiles {
			spCopy := bundledStress
			spCopy.ProjectID = canonicalID
			if spCopy.ID == "" {
				spCopy.ID = models.SlugifyName(spCopy.Name)
			}
			if spCopy.ID == "" {
				continue
			}
			if err := s.stressRepo.UpsertStressProfile(&spCopy); err != nil {
				return nil, err
			}
		}
	}

	hydrated, err := s.repo.GetProjectByID(canonicalID)
	if err != nil {
		return nil, err
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "project.import", map[string]any{
			"action":    action,
			"projectId": hydrated.ID,
			"mode":      string(mode),
		})
	}

	return &models.ImportResult{
		Action:    action,
		ProjectID: hydrated.ID,
		Project:   *hydrated,
	}, nil
}

// allocateCopyName appends -copy (and numeric suffixes on repeated collisions) until a unique name-ID is found.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) allocateCopyName(baseID, baseName string) (string, string, error) {
	candidateID := baseID + "-copy"
	candidateName := baseName + " Copy"
	for i := 2; ; i++ {
		exists, err := s.repo.ProjectExists(candidateID)
		if err != nil {
			return "", "", err
		}
		if !exists {
			return candidateID, candidateName, nil
		}
		candidateID = fmt.Sprintf("%s-copy-%d", baseID, i)
		candidateName = fmt.Sprintf("%s Copy %d", baseName, i)
	}
}
