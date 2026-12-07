// Package services coordinates project tabs, lazy loading, base URL environments, and JSON upsert portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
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

// SaveVariant creates or updates a named project Variant (e.g. Prosa, Openpay, EVO) with notes and optional API cloning from another variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) SaveVariant(
	projectID string,
	variant models.ProjectVariant,
	copyFromVariantID string,
	copyNotes bool,
) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	if projCanonical == "" {
		return nil, errors.New("project id is required")
	}
	cleanName := strings.TrimSpace(variant.Name)
	if cleanName == "" {
		return nil, errors.New("variant name is required")
	}

	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	variants := append([]models.ProjectVariant(nil), project.Variants...)
	existingID := models.SlugifyName(variant.ID)
	updatedExisting := false

	if existingID != "" {
		for i := range variants {
			if variants[i].ID == existingID {
				variants[i].Name = cleanName
				variants[i].Notes = variant.Notes
				if strings.TrimSpace(variant.Color) != "" {
					variants[i].Color = strings.TrimSpace(variant.Color)
				}
				variants[i].UpdatedAt = now
				updatedExisting = true
				break
			}
		}
	}

	var createdID string
	if !updatedExisting {
		candidateID := models.SlugifyName(cleanName)
		if candidateID == "" {
			return nil, errors.New("variant name must contain alphanumeric characters")
		}
		for _, v := range variants {
			if v.ID == candidateID {
				return nil, fmt.Errorf("variant %q (%s) already exists in project %q", cleanName, candidateID, projCanonical)
			}
		}
		notes := variant.Notes
		cleanCopyFrom := strings.TrimSpace(copyFromVariantID)
		if copyNotes && strings.TrimSpace(notes) == "" && cleanCopyFrom != "" && cleanCopyFrom != "__general__" && cleanCopyFrom != "__all__" {
			for _, v := range variants {
				if v.ID == cleanCopyFrom {
					notes = v.Notes
					break
				}
			}
		}
		color := strings.TrimSpace(variant.Color)
		if color == "" {
			color = "#A90B6A"
		}
		createdID = candidateID
		variants = append(variants, models.ProjectVariant{
			ID:        candidateID,
			Name:      cleanName,
			Notes:     notes,
			Color:     color,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	if err := s.repo.UpdateVariants(projCanonical, variants); err != nil {
		return nil, err
	}

	// If creating a new variant and copying from an existing variant/general/all, clone matching APIs, QA Flows, and Stress Profiles cleanly.
	cleanCopyFrom := strings.TrimSpace(copyFromVariantID)
	if !updatedExisting && createdID != "" && cleanCopyFrom != "" {
		matchesSource := func(itemVariant string) bool {
			v := strings.TrimSpace(itemVariant)
			switch cleanCopyFrom {
			case "__all__":
				return true
			case "__general__":
				return v == ""
			default:
				return v == cleanCopyFrom
			}
		}

		clonedAPIIDMap := make(map[string]string)
		if s.apiRepo != nil {
			allAPIs, listErr := s.apiRepo.ListAllAPIs(projCanonical)
			if listErr != nil {
				return nil, listErr
			}
			var sourceIDs []string
			for _, api := range allAPIs {
				if matchesSource(api.Variant) {
					sourceIDs = append(sourceIDs, api.ID)
				}
			}
			if len(sourceIDs) > 0 {
				var copyErr error
				clonedAPIIDMap, copyErr = s.copyAPIsToVariantWithMap(projCanonical, sourceIDs, createdID)
				if copyErr != nil {
					return nil, copyErr
				}
			}
		}

		clonedFlowIDMap := make(map[string]string)
		if s.flowRepo != nil {
			allFlows, listErr := s.flowRepo.ListAllFlows(projCanonical)
			if listErr == nil {
				for _, fl := range allFlows {
					if !matchesSource(fl.Variant) {
						continue
					}
					baseID := stripVariantSuffix(fl.ID, fl.Variant)
					newID, allocErr := s.allocateVariantFlowID(projCanonical, baseID, createdID)
					if allocErr != nil {
						return nil, allocErr
					}
					clone := fl
					clone.ID = newID
					clone.Variant = createdID
					clone.CreatedAt = ""
					clone.UpdatedAt = ""
					if len(fl.Blocks) > 0 {
						clone.Blocks = append([]models.FlowBlock(nil), fl.Blocks...)
						for bi := range clone.Blocks {
							if mapped, ok := clonedAPIIDMap[clone.Blocks[bi].APIID]; ok {
								clone.Blocks[bi].APIID = mapped
							}
						}
					}
					if err := s.flowRepo.UpsertFlow(&clone); err != nil {
						return nil, err
					}
					clonedFlowIDMap[fl.ID] = newID
				}
			}
		}

		if s.stressRepo != nil {
			allStress, listErr := s.stressRepo.ListAllStressProfiles(projCanonical)
			if listErr == nil {
				for _, sp := range allStress {
					if !matchesSource(sp.Variant) {
						continue
					}
					baseID := stripVariantSuffix(sp.ID, sp.Variant)
					newID, allocErr := s.allocateVariantStressID(projCanonical, baseID, createdID)
					if allocErr != nil {
						return nil, allocErr
					}
					clone := sp
					clone.ID = newID
					clone.Variant = createdID
					clone.CreatedAt = ""
					clone.UpdatedAt = ""
					if clone.TargetType == "flow" {
						if mapped, ok := clonedFlowIDMap[clone.TargetID]; ok {
							clone.TargetID = mapped
						}
					} else {
						if mapped, ok := clonedAPIIDMap[clone.TargetID]; ok {
							clone.TargetID = mapped
						}
					}
					if err := s.stressRepo.UpsertStressProfile(&clone); err != nil {
						return nil, err
					}
				}
			}
		}
	}

	return s.repo.GetProjectByID(projCanonical)
}

// DeleteVariant removes a variant from projectID and either soft-deletes its APIs/Flows/Stress or moves them back to General.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) DeleteVariant(projectID, variantID string, deleteAPIs bool) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	varCanonical := models.SlugifyName(variantID)
	if projCanonical == "" || varCanonical == "" {
		return nil, errors.New("project id and variant id are required")
	}

	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}

	next := make([]models.ProjectVariant, 0, len(project.Variants))
	for _, v := range project.Variants {
		if v.ID != varCanonical {
			next = append(next, v)
		}
	}

	if err := s.repo.UpdateVariants(projCanonical, next); err != nil {
		return nil, err
	}

	if s.apiRepo != nil {
		if deleteAPIs {
			if err := s.apiRepo.SoftDeleteAPIsByVariant(projCanonical, varCanonical); err != nil {
				return nil, err
			}
		} else {
			if err := s.apiRepo.ClearVariantFromAPIs(projCanonical, varCanonical); err != nil {
				return nil, err
			}
		}
	}
	if s.flowRepo != nil {
		if deleteAPIs {
			_ = s.flowRepo.SoftDeleteFlowsByVariant(projCanonical, varCanonical)
		} else {
			_ = s.flowRepo.ClearVariantFromFlows(projCanonical, varCanonical)
		}
	}
	if s.stressRepo != nil {
		if deleteAPIs {
			_ = s.stressRepo.SoftDeleteStressByVariant(projCanonical, varCanonical)
		} else {
			_ = s.stressRepo.ClearVariantFromStress(projCanonical, varCanonical)
		}
	}

	return s.repo.GetProjectByID(projCanonical)
}

// CopyAPIsToVariant clones the specified APIs into targetVariantID (empty string = General) with unique canonical IDs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) CopyAPIsToVariant(projectID string, apiIDs []string, targetVariantID string) ([]models.APISummary, error) {
	projCanonical := models.SlugifyName(projectID)
	if projCanonical == "" {
		return nil, errors.New("project id is required")
	}
	if _, err := s.copyAPIsToVariantWithMap(projCanonical, apiIDs, targetVariantID); err != nil {
		return nil, err
	}
	return s.apiRepo.ListAPISummaries(projCanonical)
}

// copyAPIsToVariantWithMap clones APIs into targetVariantID and returns an oldID->newID mapping for dependent Flows/Stress profiles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) copyAPIsToVariantWithMap(projectID string, apiIDs []string, targetVariantID string) (map[string]string, error) {
	if s.apiRepo == nil {
		return nil, errors.New("api repository is not attached")
	}
	cleanTarget := strings.TrimSpace(targetVariantID)
	if cleanTarget == "__general__" {
		cleanTarget = ""
	}
	suffix := cleanTarget
	if suffix == "" {
		suffix = "general"
	}

	idMap := make(map[string]string, len(apiIDs))
	sortOrder, _ := s.apiRepo.NextAPISortOrder(projectID)
	for _, rawID := range apiIDs {
		id := models.SlugifyName(rawID)
		if id == "" {
			continue
		}
		src, err := s.apiRepo.GetAPI(projectID, id)
		if err != nil {
			continue
		}
		baseID := stripVariantSuffix(src.ID, src.Variant)
		newID, err := s.allocateVariantAPIID(projectID, baseID, suffix)
		if err != nil {
			return nil, err
		}
		clone := *src
		clone.ID = newID
		clone.Variant = cleanTarget
		clone.SortOrder = sortOrder
		clone.CreatedAt = ""
		clone.UpdatedAt = ""
		sortOrder++
		if err := s.apiRepo.UpsertAPI(&clone); err != nil {
			return nil, err
		}
		idMap[src.ID] = newID
	}
	return idMap, nil
}

func stripVariantSuffix(id, variant string) string {
	prevVar := strings.TrimSpace(variant)
	if prevVar != "" && strings.HasSuffix(id, "-"+prevVar) {
		if trimmed := strings.TrimSuffix(id, "-"+prevVar); trimmed != "" {
			return trimmed
		}
	}
	return id
}

func (s *ProjectService) allocateVariantFlowID(projectID, baseID, suffix string) (string, error) {
	candidate := baseID + "-" + suffix
	exists, err := s.flowRepo.FlowExists(projectID, candidate)
	if err != nil {
		return "", err
	}
	if !exists {
		return candidate, nil
	}
	for i := 2; ; i++ {
		next := fmt.Sprintf("%s-%s-%d", baseID, suffix, i)
		exists, err = s.flowRepo.FlowExists(projectID, next)
		if err != nil {
			return "", err
		}
		if !exists {
			return next, nil
		}
	}
}

func (s *ProjectService) allocateVariantStressID(projectID, baseID, suffix string) (string, error) {
	candidate := baseID + "-" + suffix
	exists, err := s.stressRepo.StressProfileExists(projectID, candidate)
	if err != nil {
		return "", err
	}
	if !exists {
		return candidate, nil
	}
	for i := 2; ; i++ {
		next := fmt.Sprintf("%s-%s-%d", baseID, suffix, i)
		exists, err = s.stressRepo.StressProfileExists(projectID, next)
		if err != nil {
			return "", err
		}
		if !exists {
			return next, nil
		}
	}
}

// MoveAPIsToVariant reassigns the specified APIs to targetVariantID (empty string = General).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) MoveAPIsToVariant(projectID string, apiIDs []string, targetVariantID string) ([]models.APISummary, error) {
	projCanonical := models.SlugifyName(projectID)
	if projCanonical == "" {
		return nil, errors.New("project id is required")
	}
	if s.apiRepo == nil {
		return nil, errors.New("api repository is not attached")
	}
	cleanTarget := strings.TrimSpace(targetVariantID)
	if cleanTarget == "__general__" {
		cleanTarget = ""
	}
	if err := s.apiRepo.UpdateAPIVariants(projCanonical, apiIDs, cleanTarget); err != nil {
		return nil, err
	}
	return s.apiRepo.ListAPISummaries(projCanonical)
}

// ReorderVariants persists a new display sequence for projectID's Variants in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) ReorderVariants(projectID string, orderedIDs []string) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	if projCanonical == "" {
		return nil, errors.New("project id is required")
	}
	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]models.ProjectVariant, len(project.Variants))
	for _, v := range project.Variants {
		byID[v.ID] = v
	}
	seen := make(map[string]bool, len(project.Variants))
	next := make([]models.ProjectVariant, 0, len(project.Variants))
	for _, rawID := range orderedIDs {
		id := strings.TrimSpace(rawID)
		if v, ok := byID[id]; ok && !seen[id] {
			next = append(next, v)
			seen[id] = true
		}
	}
	for _, v := range project.Variants {
		if !seen[v.ID] {
			next = append(next, v)
		}
	}
	if err := s.repo.UpdateVariants(projCanonical, next); err != nil {
		return nil, err
	}
	return s.repo.GetProjectByID(projCanonical)
}

// SaveVariablePool creates or updates a global or variant-local VariablePool in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) SaveVariablePool(projectID string, pool models.VariablePool) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	if projCanonical == "" {
		return nil, errors.New("project id is required")
	}
	cleanName := strings.TrimSpace(pool.Name)
	if cleanName == "" {
		return nil, errors.New("pool name is required")
	}

	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}

	scope := strings.ToLower(strings.TrimSpace(pool.Scope))
	if scope != "variant" {
		scope = "global"
	}
	variantID := ""
	if scope == "variant" {
		variantID = models.SlugifyName(pool.VariantID)
		if variantID == "" {
			scope = "global"
		}
	}

	cleanValues := make([]string, 0, len(pool.Values))
	seenVal := make(map[string]bool)
	for _, raw := range pool.Values {
		v := strings.TrimSpace(raw)
		if v != "" && !seenVal[v] {
			seenVal[v] = true
			cleanValues = append(cleanValues, v)
		}
	}
	activeVal := strings.TrimSpace(pool.ActiveValue)
	if activeVal != "" && !seenVal[activeVal] {
		cleanValues = append([]string{activeVal}, cleanValues...)
	}
	if activeVal == "" && len(cleanValues) > 0 {
		activeVal = cleanValues[0]
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	pools := append([]models.VariablePool(nil), project.Pools...)
	existingID := models.SlugifyName(pool.ID)
	updated := false

	poolType := strings.ToLower(strings.TrimSpace(pool.PoolType))
	if poolType != "generator" {
		poolType = "list"
	}
	var genCopy *models.SchemaFieldAdvanced
	if poolType == "generator" && pool.Generator != nil {
		cp := *pool.Generator
		genCopy = &cp
	}

	if existingID != "" {
		for i := range pools {
			if pools[i].ID == existingID {
				pools[i].Name = cleanName
				pools[i].VariableName = strings.TrimSpace(pool.VariableName)
				pools[i].PoolType = poolType
				pools[i].Generator = genCopy
				pools[i].Scope = scope
				pools[i].VariantID = variantID
				pools[i].Values = cleanValues
				pools[i].ActiveValue = activeVal
				pools[i].Description = strings.TrimSpace(pool.Description)
				pools[i].UpdatedAt = now
				pools[i].DeletedAt = nil
				updated = true
				break
			}
		}
	}

	if !updated {
		baseID := models.SlugifyName(cleanName)
		if baseID == "" {
			return nil, errors.New("pool name must contain alphanumeric characters")
		}
		if scope == "variant" && variantID != "" {
			baseID = baseID + "-" + variantID
		}
		newID := baseID
		for idx := 2; ; idx++ {
			collision := false
			for _, p := range pools {
				if p.ID == newID {
					collision = true
					break
				}
			}
			if !collision {
				break
			}
			newID = fmt.Sprintf("%s-%d", baseID, idx)
		}
		pools = append(pools, models.VariablePool{
			ID:           newID,
			Name:         cleanName,
			VariableName: strings.TrimSpace(pool.VariableName),
			PoolType:     poolType,
			Generator:    genCopy,
			Scope:        scope,
			VariantID:    variantID,
			Values:       cleanValues,
			ActiveValue:  activeVal,
			Description:  strings.TrimSpace(pool.Description),
			UpdatedAt:    now,
		})
	}

	if err := s.repo.UpdatePools(projCanonical, pools); err != nil {
		return nil, err
	}
	return s.repo.GetProjectByID(projCanonical)
}

// DeleteVariablePool soft-deletes poolID by setting DeletedAt so existing APIs and QA flows referencing it never break.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) DeleteVariablePool(projectID, poolID string) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	cleanPoolID := models.SlugifyName(poolID)
	if projCanonical == "" || cleanPoolID == "" {
		return nil, errors.New("project id and pool id are required")
	}
	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	pools := append([]models.VariablePool(nil), project.Pools...)
	for i := range pools {
		if pools[i].ID == cleanPoolID {
			del := now
			pools[i].DeletedAt = &del
			pools[i].UpdatedAt = now
			break
		}
	}
	if err := s.repo.UpdatePools(projCanonical, pools); err != nil {
		return nil, err
	}
	return s.repo.GetProjectByID(projCanonical)
}

// RestoreVariablePool clears the soft-delete flag on poolID so it becomes active again across APIs and QA flows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) RestoreVariablePool(projectID, poolID string) (*models.Project, error) {
	projCanonical := models.SlugifyName(projectID)
	cleanPoolID := models.SlugifyName(poolID)
	if projCanonical == "" || cleanPoolID == "" {
		return nil, errors.New("project id and pool id are required")
	}
	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	pools := append([]models.VariablePool(nil), project.Pools...)
	for i := range pools {
		if pools[i].ID == cleanPoolID {
			pools[i].DeletedAt = nil
			pools[i].UpdatedAt = now
			break
		}
	}
	if err := s.repo.UpdatePools(projCanonical, pools); err != nil {
		return nil, err
	}
	return s.repo.GetProjectByID(projCanonical)
}

// PropagateVariablePool updates a pool's ActiveValue and immediately writes that value into every consuming API's RawBody and field defaultValue (respecting global vs variant scope).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) PropagateVariablePool(projectID, poolID, activeValue string) (*models.PoolPropagationResult, error) {
	projCanonical := models.SlugifyName(projectID)
	cleanPoolID := models.SlugifyName(poolID)
	if projCanonical == "" || cleanPoolID == "" {
		return nil, errors.New("project id and pool id are required")
	}
	project, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}

	pools := append([]models.VariablePool(nil), project.Pools...)
	foundIdx := -1
	for i := range pools {
		if pools[i].ID == cleanPoolID {
			foundIdx = i
			break
		}
	}
	if foundIdx == -1 {
		return nil, fmt.Errorf("variable pool %q not found", cleanPoolID)
	}

	cleanVal := strings.TrimSpace(activeValue)
	pools[foundIdx].ActiveValue = cleanVal
	if cleanVal != "" {
		exists := false
		for _, v := range pools[foundIdx].Values {
			if v == cleanVal {
				exists = true
				break
			}
		}
		if !exists {
			pools[foundIdx].Values = append([]string{cleanVal}, pools[foundIdx].Values...)
		}
	}
	pools[foundIdx].UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)

	if err := s.repo.UpdatePools(projCanonical, pools); err != nil {
		return nil, err
	}

	targetPool := pools[foundIdx]
	updatedIDs := make([]string, 0)

	if s.apiRepo != nil {
		allAPIs, listErr := s.apiRepo.ListAllAPIs(projCanonical)
		if listErr != nil {
			return nil, listErr
		}
		for i := range allAPIs {
			api := &allAPIs[i]
			if strings.ToLower(strings.TrimSpace(targetPool.Scope)) == "variant" && strings.TrimSpace(targetPool.VariantID) != "" {
				if strings.TrimSpace(api.Variant) != strings.TrimSpace(targetPool.VariantID) {
					continue
				}
			}
			touched := false
			for fi := range api.Schema {
				f := &api.Schema[fi]
				if f.Advanced != nil &&
					strings.ToLower(strings.TrimSpace(f.Advanced.Mode)) == "pool" &&
					strings.TrimSpace(f.Advanced.PoolID) == targetPool.ID {
					f.DefaultValue = cleanVal
					touched = true
				}
			}
			if touched {
				ApplyVariablePools(api, []models.VariablePool{targetPool})
				if saveErr := s.apiRepo.UpsertAPI(api); saveErr != nil {
					return nil, saveErr
				}
				updatedIDs = append(updatedIDs, api.ID)
			}
		}
	}

	hydrated, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}
	return &models.PoolPropagationResult{
		PoolID:          targetPool.ID,
		ActiveValue:     cleanVal,
		UpdatedAPICount: len(updatedIDs),
		UpdatedAPIIDs:   updatedIDs,
		Project:         *hydrated,
	}, nil
}

// AutoBindVariablePool scans all in-scope APIs (respecting global vs variant pool scope) and converts any Schema or RawBody JSON field
// matching the specified variable name(s) into a VariablePool binding, optionally applying the pool's active value right away.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) AutoBindVariablePool(
	projectID string,
	poolID string,
	fieldNamesRaw string,
	applyActiveValue bool,
	dryRun bool,
) (*models.PoolAutoBindResult, error) {
	projCanonical := models.SlugifyName(projectID)
	cleanPoolID := strings.TrimSpace(poolID)
	if projCanonical == "" || cleanPoolID == "" {
		return nil, errors.New("project id and pool id are required")
	}

	proj, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}

	foundIdx := -1
	for i := range proj.Pools {
		if strings.TrimSpace(proj.Pools[i].ID) == cleanPoolID {
			foundIdx = i
			break
		}
	}
	if foundIdx == -1 {
		return nil, fmt.Errorf("variable pool %q not found", cleanPoolID)
	}

	rawSpec := strings.TrimSpace(fieldNamesRaw)
	if rawSpec == "" {
		rawSpec = strings.TrimSpace(proj.Pools[foundIdx].VariableName)
	}
	fieldNames := parsePoolFieldNames(rawSpec)
	if len(fieldNames) == 0 {
		return nil, errors.New("at least one variable / JSON field name is required")
	}

	targetSet := make(map[string]bool, len(fieldNames))
	for _, fn := range fieldNames {
		targetSet[strings.ToLower(fn)] = true
	}

	if !dryRun && rawSpec != "" && strings.TrimSpace(proj.Pools[foundIdx].VariableName) != rawSpec {
		pools := append([]models.VariablePool(nil), proj.Pools...)
		pools[foundIdx].VariableName = rawSpec
		pools[foundIdx].UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if err := s.repo.UpdatePools(projCanonical, pools); err != nil {
			return nil, err
		}
		proj.Pools = pools
	}

	targetPool := proj.Pools[foundIdx]
	updatedIDs := make([]string, 0)
	updatedNames := make([]string, 0)
	matchedFieldsTotal := 0

	matchesTarget := func(dotPath string) bool {
		clean := strings.TrimSpace(dotPath)
		if clean == "" {
			return false
		}
		lowerFull := strings.ToLower(clean)
		if targetSet[lowerFull] {
			return true
		}
		leaf := lowerFull
		if dot := strings.LastIndex(lowerFull, "."); dot >= 0 && dot+1 < len(lowerFull) {
			leaf = lowerFull[dot+1:]
		}
		return targetSet[leaf]
	}

	if s.apiRepo != nil {
		allAPIs, listErr := s.apiRepo.ListAllAPIs(projCanonical)
		if listErr != nil {
			return nil, listErr
		}

		for i := range allAPIs {
			api := &allAPIs[i]
			if strings.ToLower(strings.TrimSpace(targetPool.Scope)) == "variant" && strings.TrimSpace(targetPool.VariantID) != "" {
				if strings.TrimSpace(api.Variant) != strings.TrimSpace(targetPool.VariantID) {
					continue
				}
			}

			seenPaths := make(map[string]bool, len(api.Schema))
			apiMatches := 0

			// 1. Convert matching existing Schema fields.
			for fi := range api.Schema {
				f := &api.Schema[fi]
				p := strings.TrimSpace(f.Path)
				if p != "" {
					seenPaths[p] = true
				}
				if !matchesTarget(p) {
					continue
				}
				apiMatches++
				if !dryRun {
					f.Advanced = &models.SchemaFieldAdvanced{
						Mode:   "pool",
						PoolID: targetPool.ID,
					}
					if applyActiveValue && targetPool.ActiveValue != "" {
						f.DefaultValue = targetPool.ActiveValue
					}
				}
			}

			// 2. Discover matching keys inside RawBody JSON not yet declared in Schema.
			if raw := strings.TrimSpace(api.RawBody); raw != "" {
				var obj map[string]any
				dec := json.NewDecoder(strings.NewReader(raw))
				dec.UseNumber()
				if dec.Decode(&obj) == nil && obj != nil {
					for _, leaf := range collectJSONLeafFields(obj, "") {
						if seenPaths[leaf.path] || !matchesTarget(leaf.path) {
							continue
						}
						seenPaths[leaf.path] = true
						apiMatches++
						if !dryRun {
							defVal := leaf.defaultStr
							if applyActiveValue && targetPool.ActiveValue != "" {
								defVal = targetPool.ActiveValue
							}
							api.Schema = append(api.Schema, models.SchemaFieldDef{
								Path:         leaf.path,
								Label:        leaf.key,
								Type:         leaf.fieldType,
								DefaultValue: defVal,
								Advanced: &models.SchemaFieldAdvanced{
									Mode:   "pool",
									PoolID: targetPool.ID,
								},
							})
						}
					}
				}
			}

			if apiMatches > 0 {
				matchedFieldsTotal += apiMatches
				updatedIDs = append(updatedIDs, api.ID)
				updatedNames = append(updatedNames, api.Name)
				if !dryRun {
					if applyActiveValue && targetPool.ActiveValue != "" {
						ApplyVariablePools(api, []models.VariablePool{targetPool})
					}
					if saveErr := s.apiRepo.UpsertAPI(api); saveErr != nil {
						return nil, saveErr
					}
				}
			}
		}
	}

	hydrated, err := s.repo.GetProjectByID(projCanonical)
	if err != nil {
		return nil, err
	}
	return &models.PoolAutoBindResult{
		PoolID:            targetPool.ID,
		FieldNames:        fieldNames,
		DryRun:            dryRun,
		MatchedAPICount:   len(updatedIDs),
		MatchedFieldCount: matchedFieldsTotal,
		UpdatedAPIIDs:     updatedIDs,
		UpdatedAPINames:   updatedNames,
		Project:           *hydrated,
	}, nil
}

type jsonLeafField struct {
	path       string
	key        string
	fieldType  string
	defaultStr string
}

// collectJSONLeafFields recursively gathers scalar JSON leaf fields from a parsed object map in deterministic order.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func collectJSONLeafFields(obj map[string]any, prefix string) []jsonLeafField {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]jsonLeafField, 0)
	for _, k := range keys {
		v := obj[k]
		fullPath := k
		if prefix != "" {
			fullPath = prefix + "." + k
		}
		switch typed := v.(type) {
		case map[string]any:
			out = append(out, collectJSONLeafFields(typed, fullPath)...)
		case []any:
			// Skip array containers so we don't corrupt array structures with scalar pool values.
			continue
		case bool:
			out = append(out, jsonLeafField{path: fullPath, key: k, fieldType: "boolean", defaultStr: fmt.Sprintf("%t", typed)})
		case json.Number:
			ft := "integer"
			if strings.Contains(typed.String(), ".") {
				ft = "number"
			}
			out = append(out, jsonLeafField{path: fullPath, key: k, fieldType: ft, defaultStr: typed.String()})
		case float64:
			out = append(out, jsonLeafField{path: fullPath, key: k, fieldType: "number", defaultStr: fmt.Sprintf("%v", typed)})
		case string:
			out = append(out, jsonLeafField{path: fullPath, key: k, fieldType: "string", defaultStr: typed})
		default:
			out = append(out, jsonLeafField{path: fullPath, key: k, fieldType: "string", defaultStr: ""})
		}
	}
	return out
}

// parsePoolFieldNames splits comma, semicolon, or newline-delimited variable names into a deduplicated slice.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func parsePoolFieldNames(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})
	seen := make(map[string]bool, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		clean := strings.TrimSpace(p)
		if clean == "" {
			continue
		}
		key := strings.ToLower(clean)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, clean)
	}
	return out
}

// allocateVariantAPIID finds an unused canonical API ID within projectID using a variant-scoped suffix.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) allocateVariantAPIID(projectID, baseID, suffix string) (string, error) {
	candidate := baseID + "-" + suffix
	exists, err := s.apiRepo.APIExists(projectID, candidate)
	if err != nil {
		return "", err
	}
	if !exists {
		return candidate, nil
	}
	for i := 2; ; i++ {
		next := fmt.Sprintf("%s-%s-%d", baseID, suffix, i)
		exists, err = s.apiRepo.APIExists(projectID, next)
		if err != nil {
			return "", err
		}
		if !exists {
			return next, nil
		}
	}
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
			Variants:       project.Variants,
			Pools:          project.Pools,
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
		Variants:      bundle.Project.Variants,
		Pools:         bundle.Project.Pools,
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

// mergeAuthConfigPreserveSecrets adopts incoming auth config while preserving existing local secrets when the bundle was exported with scrubbed secrets.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func mergeAuthConfigPreserveSecrets(existing, incoming models.AuthConfig) models.AuthConfig {
	merged := incoming
	if strings.TrimSpace(existing.Type) != strings.TrimSpace(incoming.Type) {
		return merged
	}
	if merged.Token == "" {
		merged.Token = existing.Token
	}
	if merged.Password == "" {
		merged.Password = existing.Password
	}
	if merged.JWTSecret == "" {
		merged.JWTSecret = existing.JWTSecret
	}
	if merged.OAuth2ClientSecret == "" {
		merged.OAuth2ClientSecret = existing.OAuth2ClientSecret
	}
	if merged.OAuth2Password == "" {
		merged.OAuth2Password = existing.OAuth2Password
	}
	if merged.OAuth2RefreshToken == "" {
		merged.OAuth2RefreshToken = existing.OAuth2RefreshToken
	}
	if merged.APIKeyValue == "" {
		merged.APIKeyValue = existing.APIKeyValue
	}
	return merged
}

// InjectProjectJSON smart-merges a single lpost.project v1 solution bundle into targetProjectID:
// matching items (environments, variants, pools, variables, APIs, QA flows, stress profiles) are updated,
// missing items are added, and existing teammate items not present in the bundle are never deleted.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ProjectService) InjectProjectJSON(targetProjectID, rawJSON string) (*models.ProjectMergeResult, error) {
	canonicalTarget := models.SlugifyName(targetProjectID)
	if canonicalTarget == "" {
		return nil, errors.New("target project id is required to inject a solution bundle")
	}

	var bundle models.ProjectExportBundle
	if err := json.Unmarshal([]byte(rawJSON), &bundle); err != nil {
		if s.logger != nil {
			s.logger.WriteFailureSnapshot("project.inject", canonicalTarget, "", err, nil)
		}
		return nil, fmt.Errorf("parse lpost.project json: %w", err)
	}
	if bundle.Kind != models.KindProject {
		return nil, fmt.Errorf("unsupported bundle kind %q: expected %q", bundle.Kind, models.KindProject)
	}
	if bundle.SchemaVersion != models.SchemaVersion {
		return nil, fmt.Errorf("unsupported schemaVersion %d: expected %d", bundle.SchemaVersion, models.SchemaVersion)
	}

	existing, err := s.repo.GetProjectByID(canonicalTarget)
	if err != nil {
		return nil, err
	}

	res := &models.ProjectMergeResult{
		Action:      "merged",
		ProjectID:   existing.ID,
		ProjectName: existing.Name,
	}

	// 1. Merge project-level variables key-by-key without wiping existing keys.
	mergedVars := make(map[string]string, len(existing.Variables)+len(bundle.Project.Variables))
	for k, v := range existing.Variables {
		mergedVars[k] = v
	}
	for k, v := range bundle.Project.Variables {
		if _, had := mergedVars[k]; had {
			res.VariablesUpdated++
		} else {
			res.VariablesAdded++
		}
		mergedVars[k] = v
	}

	// 2. Merge environments by canonical ID, preserving existing teammate environments and merging env variables.
	mergedEnvs := make([]models.ProjectEnvironment, len(existing.Environments))
	copy(mergedEnvs, existing.Environments)
	envIdx := make(map[string]int, len(mergedEnvs))
	maxEnvOrder := -1
	for i := range mergedEnvs {
		envIdx[mergedEnvs[i].ID] = i
		if mergedEnvs[i].SortOrder > maxEnvOrder {
			maxEnvOrder = mergedEnvs[i].SortOrder
		}
	}
	for _, e := range bundle.Project.Environments {
		eName := strings.TrimSpace(e.Name)
		if eName == "" {
			eName = strings.TrimSpace(e.ID)
		}
		eID := models.SlugifyName(e.ID)
		if eID == "" {
			eID = models.SlugifyName(eName)
		}
		if eID == "" {
			continue
		}
		if idx, exists := envIdx[eID]; exists {
			if eName != "" {
				mergedEnvs[idx].Name = eName
			}
			if trimmedURL := strings.TrimSpace(e.BaseURL); trimmedURL != "" {
				mergedEnvs[idx].BaseURL = trimmedURL
			}
			mergedEnvs[idx].IsDefault = e.IsDefault
			envVars := make(map[string]string, len(mergedEnvs[idx].Variables)+len(e.Variables))
			for k, v := range mergedEnvs[idx].Variables {
				envVars[k] = v
			}
			for k, v := range e.Variables {
				envVars[k] = v
			}
			mergedEnvs[idx].Variables = envVars
			res.EnvironmentsUpdated++
		} else {
			maxEnvOrder++
			envVars := make(map[string]string, len(e.Variables))
			for k, v := range e.Variables {
				envVars[k] = v
			}
			mergedEnvs = append(mergedEnvs, models.ProjectEnvironment{
				ID:        eID,
				ProjectID: existing.ID,
				Name:      eName,
				BaseURL:   strings.TrimSpace(e.BaseURL),
				Variables: envVars,
				IsDefault: e.IsDefault,
				SortOrder: maxEnvOrder,
			})
			envIdx[eID] = len(mergedEnvs) - 1
			res.EnvironmentsAdded++
		}
	}

	// 3. Merge project variants by canonical ID without removing local variants.
	mergedVariants := make([]models.ProjectVariant, len(existing.Variants))
	copy(mergedVariants, existing.Variants)
	varIdx := make(map[string]int, len(mergedVariants))
	for i := range mergedVariants {
		varIdx[mergedVariants[i].ID] = i
	}
	for _, v := range bundle.Project.Variants {
		vID := models.SlugifyName(v.ID)
		if vID == "" {
			vID = models.SlugifyName(v.Name)
		}
		if vID == "" {
			continue
		}
		vCopy := v
		vCopy.ID = vID
		if idx, exists := varIdx[vID]; exists {
			mergedVariants[idx] = vCopy
			res.VariantsUpdated++
		} else {
			mergedVariants = append(mergedVariants, vCopy)
			varIdx[vID] = len(mergedVariants) - 1
			res.VariantsAdded++
		}
	}

	// 4. Merge variable pools by canonical ID without deleting teammate pools.
	mergedPools := make([]models.VariablePool, len(existing.Pools))
	copy(mergedPools, existing.Pools)
	poolIdx := make(map[string]int, len(mergedPools))
	for i := range mergedPools {
		poolIdx[mergedPools[i].ID] = i
	}
	for _, p := range bundle.Project.Pools {
		pID := models.SlugifyName(p.ID)
		if pID == "" {
			pID = models.SlugifyName(p.Name)
		}
		if pID == "" {
			continue
		}
		pCopy := p
		pCopy.ID = pID
		if idx, exists := poolIdx[pID]; exists {
			mergedPools[idx] = pCopy
			res.PoolsUpdated++
		} else {
			mergedPools = append(mergedPools, pCopy)
			poolIdx[pID] = len(mergedPools) - 1
			res.PoolsAdded++
		}
	}

	// 5. Merge GlobalAuth only when the incoming bundle defines a non-empty auth configuration.
	mergedAuth := existing.GlobalAuth
	if incomingType := strings.TrimSpace(bundle.Project.GlobalAuth.Type); incomingType != "" && incomingType != "none" {
		mergedAuth = mergeAuthConfigPreserveSecrets(existing.GlobalAuth, bundle.Project.GlobalAuth)
		res.GlobalAuthUpdated = true
	}

	mergedDescription := existing.Description
	if strings.TrimSpace(mergedDescription) == "" && strings.TrimSpace(bundle.Project.Description) != "" {
		mergedDescription = strings.TrimSpace(bundle.Project.Description)
	}
	mergedActiveEnv := existing.ActiveEnvID
	if strings.TrimSpace(mergedActiveEnv) == "" {
		mergedActiveEnv = models.SlugifyName(bundle.Project.ActiveEnvID)
		if mergedActiveEnv == "" && len(mergedEnvs) > 0 {
			mergedActiveEnv = mergedEnvs[0].ID
		}
	}
	mergedCustomBaseURL := existing.CustomBaseURL
	if strings.TrimSpace(mergedCustomBaseURL) == "" && strings.TrimSpace(bundle.Project.CustomBaseURL) != "" {
		mergedCustomBaseURL = strings.TrimSpace(bundle.Project.CustomBaseURL)
	}

	mergedProject := &models.Project{
		ID:            existing.ID,
		Name:          existing.Name,
		Description:   mergedDescription,
		ActiveEnvID:   mergedActiveEnv,
		CustomBaseURL: mergedCustomBaseURL,
		Variables:     mergedVars,
		GlobalAuth:    mergedAuth,
		Variants:      mergedVariants,
		Pools:         mergedPools,
		SortOrder:     existing.SortOrder,
		IsOpen:        true,
		CreatedAt:     existing.CreatedAt,
		Environments:  mergedEnvs,
	}

	if err := s.repo.UpsertProject(mergedProject); err != nil {
		return nil, err
	}

	// 6. Merge APIs into target project (update matching by ID, add missing, never delete others).
	if s.apiRepo != nil && len(bundle.Project.APIs) > 0 {
		existingAPIs := make(map[string]bool)
		if summaries, listErr := s.apiRepo.ListAPISummaries(existing.ID); listErr == nil {
			for _, sm := range summaries {
				existingAPIs[sm.ID] = true
			}
		}
		for _, bundledAPI := range bundle.Project.APIs {
			apiCopy := bundledAPI
			apiCopy.ProjectID = existing.ID
			if apiCopy.ID == "" {
				apiCopy.ID = models.SlugifyName(apiCopy.Name)
			}
			if apiCopy.ID == "" {
				continue
			}
			if existingAPIs[apiCopy.ID] {
				if oldAPI, gErr := s.apiRepo.GetAPI(existing.ID, apiCopy.ID); gErr == nil {
					apiCopy.Auth = mergeAuthConfigPreserveSecrets(oldAPI.Auth, apiCopy.Auth)
				}
				res.APIsUpdated++
			} else {
				res.APIsAdded++
				existingAPIs[apiCopy.ID] = true
			}
			if err := s.apiRepo.UpsertAPI(&apiCopy); err != nil {
				return nil, err
			}
		}
	}

	// 7. Merge QA Flows into target project (update matching by ID, add missing, never delete others).
	if s.flowRepo != nil && len(bundle.Project.Flows) > 0 {
		existingFlows := make(map[string]bool)
		if summaries, listErr := s.flowRepo.ListFlowSummaries(existing.ID); listErr == nil {
			for _, sm := range summaries {
				existingFlows[sm.ID] = true
			}
		}
		for _, bundledFlow := range bundle.Project.Flows {
			flowCopy := bundledFlow
			flowCopy.ProjectID = existing.ID
			if flowCopy.ID == "" {
				flowCopy.ID = models.SlugifyName(flowCopy.Name)
			}
			if flowCopy.ID == "" {
				continue
			}
			if existingFlows[flowCopy.ID] {
				res.FlowsUpdated++
			} else {
				res.FlowsAdded++
				existingFlows[flowCopy.ID] = true
			}
			if err := s.flowRepo.UpsertFlow(&flowCopy); err != nil {
				return nil, err
			}
		}
	}

	// 8. Merge Stress Profiles into target project (update matching by ID, add missing, never delete others).
	if s.stressRepo != nil && len(bundle.Project.StressProfiles) > 0 {
		existingStress := make(map[string]bool)
		if summaries, listErr := s.stressRepo.ListStressSummaries(existing.ID); listErr == nil {
			for _, sm := range summaries {
				existingStress[sm.ID] = true
			}
		}
		for _, bundledStress := range bundle.Project.StressProfiles {
			spCopy := bundledStress
			spCopy.ProjectID = existing.ID
			if spCopy.ID == "" {
				spCopy.ID = models.SlugifyName(spCopy.Name)
			}
			if spCopy.ID == "" {
				continue
			}
			if existingStress[spCopy.ID] {
				res.StressUpdated++
			} else {
				res.StressAdded++
				existingStress[spCopy.ID] = true
			}
			if err := s.stressRepo.UpsertStressProfile(&spCopy); err != nil {
				return nil, err
			}
		}
	}

	hydrated, err := s.repo.GetProjectByID(existing.ID)
	if err != nil {
		return nil, err
	}
	res.Project = *hydrated

	if s.logger != nil {
		s.logger.LogEvent("info", "project.inject", map[string]any{
			"projectId":  hydrated.ID,
			"apisAdded":  res.APIsAdded,
			"apisUpd":    res.APIsUpdated,
			"flowsAdded": res.FlowsAdded,
			"flowsUpd":   res.FlowsUpdated,
			"poolsAdded": res.PoolsAdded,
			"poolsUpd":   res.PoolsUpdated,
		})
	}

	return res, nil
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
