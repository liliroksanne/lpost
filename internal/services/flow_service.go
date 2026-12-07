// Package services implements Phase 3 visual block workflow execution, variable extraction, conditional branching, batch runs, and lpost.flow portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
)

// FlowService orchestrates workflow CRUD, parameterized execution, batch scenario runs, and lpost.flow import/export.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowService struct {
	flowRepo    *repositories.FlowRepository
	apiRepo     *repositories.APIRepository
	projectRepo *repositories.ProjectRepository
	apiSvc      *APIService
	logger      *LoggerService
	seqMu       sync.Mutex
	seqCursors  map[string]int64
}

// NewFlowService constructs a FlowService wired to Phase 2 API execution and Phase 3 flow persistence.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewFlowService(
	flowRepo *repositories.FlowRepository,
	apiRepo *repositories.APIRepository,
	projectRepo *repositories.ProjectRepository,
	apiSvc *APIService,
	logger *LoggerService,
) *FlowService {
	return &FlowService{
		flowRepo:    flowRepo,
		apiRepo:     apiRepo,
		projectRepo: projectRepo,
		apiSvc:      apiSvc,
		logger:      logger,
	}
}

// ListFlows returns lightweight workflow headers strictly for the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ListFlows(projectID string) ([]models.FlowSummary, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	return s.flowRepo.ListFlowSummaries(projID)
}

// GetFlow hydrates a single workflow definition from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) GetFlow(projectID, flowID string) (*models.FlowDefinition, error) {
	projID := models.SlugifyName(projectID)
	id := models.SlugifyName(flowID)
	if projID == "" || id == "" {
		return nil, errors.New("project id and flow id are required")
	}
	return s.flowRepo.GetFlow(projID, id)
}

// CreateFlow creates a new visual workflow uniquely identified by normalized name inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) CreateFlow(projectID, name, description string) (*models.FlowDefinition, error) {
	return s.CreateFlowWithVariant(projectID, name, description, "")
}

// CreateFlowWithVariant creates a new visual workflow scoped to an optional variant, auto-suffixing canonical ID on cross-variant name reuse.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) CreateFlowWithVariant(projectID, name, description, variant string) (*models.FlowDefinition, error) {
	projID := models.SlugifyName(projectID)
	cleanName := strings.TrimSpace(name)
	cleanVariant := models.SlugifyName(variant)
	flowID := models.SlugifyName(cleanName)
	if projID == "" || flowID == "" {
		return nil, errors.New("project id and valid workflow name are required")
	}
	exists, err := s.flowRepo.FlowExists(projID, flowID)
	if err != nil {
		return nil, err
	}
	if exists {
		if cleanVariant != "" {
			base := flowID + "-" + cleanVariant
			for i := 1; ; i++ {
				cand := base
				if i > 1 {
					cand = fmt.Sprintf("%s-%d", base, i)
				}
				taken, cErr := s.flowRepo.FlowExists(projID, cand)
				if cErr != nil {
					return nil, cErr
				}
				if !taken {
					flowID = cand
					break
				}
			}
		} else {
			return nil, fmt.Errorf("workflow %q (%s) already exists in project %q", cleanName, flowID, projID)
		}
	}

	sortOrder, _ := s.flowRepo.NextFlowSortOrder(projID)
	flow := &models.FlowDefinition{
		ID:             flowID,
		ProjectID:      projID,
		Variant:        cleanVariant,
		Name:           cleanName,
		Description:    strings.TrimSpace(description),
		SortOrder:      sortOrder,
		InputParams:    []models.FlowInputParam{},
		Blocks:         []models.FlowBlock{},
		BatchScenarios: []models.BatchScenarioRow{},
	}
	if err := s.flowRepo.UpsertFlow(flow); err != nil {
		return nil, err
	}
	return s.flowRepo.GetFlow(projID, flowID)
}

// SaveFlow persists edits to a workflow definition in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) SaveFlow(flow models.FlowDefinition) (*models.FlowDefinition, error) {
	projID := models.SlugifyName(flow.ProjectID)
	cleanName := strings.TrimSpace(flow.Name)
	flowID := models.SlugifyName(flow.ID)
	if flowID == "" {
		flowID = models.SlugifyName(cleanName)
	}
	if projID == "" || flowID == "" {
		return nil, errors.New("project id and workflow name are required")
	}
	flow.ProjectID = projID
	flow.ID = flowID
	if cleanName == "" {
		flow.Name = flowID
	} else {
		flow.Name = cleanName
	}
	if err := s.flowRepo.UpsertFlow(&flow); err != nil {
		return nil, err
	}
	s.resetFlowSequenceCursors(projID, flowID)
	return s.flowRepo.GetFlow(projID, flowID)
}

// resetFlowSequenceCursors clears cached in-memory pool sequence cursors for a saved flow so manual resets take effect immediately.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) resetFlowSequenceCursors(projectID, flowID string) {
	prefix := fmt.Sprintf("%s:%s:", projectID, flowID)
	s.seqMu.Lock()
	defer s.seqMu.Unlock()
	for k := range s.seqCursors {
		if strings.HasPrefix(k, prefix) {
			delete(s.seqCursors, k)
		}
	}
}

// nextEntrySequence atomically returns the next sequential value/index for any PoolUpdateEntry across runs, loops, batches, and concurrent stress VUs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) nextEntrySequence(scopeKey string, seqStart, seqCurrent int64, mode string) (int64, int64) {
	s.seqMu.Lock()
	defer s.seqMu.Unlock()
	if s.seqCursors == nil {
		s.seqCursors = make(map[string]int64)
	}
	cur, ok := s.seqCursors[scopeKey]
	if !ok {
		if mode == "counter" {
			start := seqStart
			if start == 0 && seqCurrent == 0 {
				start = 1
			}
			cur = seqCurrent
			if cur < start {
				cur = start
			}
		} else {
			cur = seqCurrent
			if cur < 0 {
				cur = 0
			}
		}
	}
	next := cur + 1
	s.seqCursors[scopeKey] = next
	return cur, next
}

// RenameFlow updates a workflow's display name and canonical name-ID atomically.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) RenameFlow(projectID, oldID, newName string) (*models.FlowDefinition, error) {
	projID := models.SlugifyName(projectID)
	oldCanonical := models.SlugifyName(oldID)
	cleanName := strings.TrimSpace(newName)
	newCanonical := models.SlugifyName(cleanName)
	if projID == "" || oldCanonical == "" || newCanonical == "" {
		return nil, errors.New("project id, source flow id, and new flow name are required")
	}
	if err := s.flowRepo.RenameFlow(projID, oldCanonical, newCanonical, cleanName); err != nil {
		return nil, err
	}
	return s.flowRepo.GetFlow(projID, newCanonical)
}

// DeleteFlow soft-deletes a workflow from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) DeleteFlow(projectID, flowID string) error {
	return s.flowRepo.SoftDeleteFlow(models.SlugifyName(projectID), models.SlugifyName(flowID))
}

// ReorderFlows updates the display order of QA workflows within projectID and returns the refreshed summary list.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ReorderFlows(projectID string, orderedIDs []string) ([]models.FlowSummary, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	if err := s.flowRepo.ReorderFlows(projID, orderedIDs); err != nil {
		return nil, err
	}
	return s.flowRepo.ListFlowSummaries(projID)
}

// ExecuteFlow loads and runs a saved workflow end-to-end with runtime parameter and Base URL overrides.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ExecuteFlow(
	projectID string,
	flowID string,
	envOverride string,
	baseURLOverride string,
	varOverrides map[string]string,
	progress ...func(models.FlowProgress),
) (*models.FlowRunResult, error) {
	projID := models.SlugifyName(projectID)
	project, err := s.projectRepo.GetProjectByID(projID)
	if err != nil {
		return nil, err
	}
	flow, err := s.GetFlow(projID, flowID)
	if err != nil {
		return nil, err
	}
	return s.ExecuteFlowDefinition(project, flow, envOverride, baseURLOverride, varOverrides, "", progress...)
}

// ExecuteFlowDefinition executes a workflow definition in memory without altering saved defaults.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ExecuteFlowDefinition(
	project *models.Project,
	flow *models.FlowDefinition,
	envOverride string,
	baseURLOverride string,
	varOverrides map[string]string,
	scenarioName string,
	progress ...func(models.FlowProgress),
) (*models.FlowRunResult, error) {
	return s.executeFlowWithIsolation(project, flow, envOverride, baseURLOverride, varOverrides, nil, "", true, scenarioName, progress...)
}

// ExecuteFlowIsolatedForStress executes a QA flow inside a fully isolated concurrent context per Virtual User.
// Any stress-level PoolUpdates are evaluated into this VU's private vars and flowPoolOverrides so parallel VUs never collide,
// and SQLite flow cursor writes are skipped during high-concurrency runs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ExecuteFlowIsolatedForStress(
	project *models.Project,
	flow *models.FlowDefinition,
	envOverride string,
	baseURLOverride string,
	varOverrides map[string]string,
	stressPoolUpdates []models.PoolUpdateEntry,
	stressScopeKey string,
	scenarioName string,
) (*models.FlowRunResult, error) {
	return s.executeFlowWithIsolation(project, flow, envOverride, baseURLOverride, varOverrides, stressPoolUpdates, stressScopeKey, false, scenarioName)
}

// executeFlowWithIsolation runs a flow with isolated per-run maps (vars, flowResponses, flowPoolOverrides, visited) and optional initial stress pool updates.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) executeFlowWithIsolation(
	project *models.Project,
	flow *models.FlowDefinition,
	envOverride string,
	baseURLOverride string,
	varOverrides map[string]string,
	initialPoolUpdates []models.PoolUpdateEntry,
	initialScopePrefix string,
	persistCursors bool,
	scenarioName string,
	progress ...func(models.FlowProgress),
) (*models.FlowRunResult, error) {
	if project == nil || flow == nil {
		return nil, errors.New("project and workflow definition are required")
	}

	_, resolvedBaseURL, baseVars := s.apiSvc.resolveRuntimeEnv(project, envOverride, baseURLOverride)
	vars := make(map[string]string, len(baseVars)+len(flow.InputParams)+len(varOverrides))
	for k, v := range baseVars {
		vars[k] = v
	}
	for _, p := range flow.InputParams {
		if strings.TrimSpace(p.Name) != "" {
			vars[strings.TrimSpace(p.Name)] = p.DefaultValue
		}
	}
	cleanOverrides := make(map[string]string, len(varOverrides))
	for k, v := range varOverrides {
		key := strings.TrimSpace(k)
		if key != "" {
			vars[key] = v
			cleanOverrides[key] = v
		}
	}

	blockIndexByID := make(map[string]int, len(flow.Blocks))
	for i, blk := range flow.Blocks {
		blockIndexByID[blk.ID] = i
	}

	started := time.Now()
	steps := make([]models.FlowStepTrace, 0, len(flow.Blocks))
	runID := fmt.Sprintf("flow-%d-%d", time.Now().UTC().UnixNano(), atomic.AddUint64(&executionIDSeq, 1))
	publish := func(step models.FlowStepTrace) {
		for _, notify := range progress {
			notify(models.FlowProgress{
				RunID: runID, ProjectID: project.ID, FlowID: flow.ID, ScenarioName: scenarioName, Step: step,
			})
		}
	}
	appendStep := func(step models.FlowStepTrace) {
		steps = append(steps, step)
		publish(step)
	}
	lastHTTPStatus := 0
	lastRespBody := ""
	flowResponses := make(map[string]string)
	flowPoolOverrides := make(map[string]string)
	// Map blockID -> entryIndex -> updated cursor so multi-entry pool_update blocks persist cursors cleanly.
	poolSeqUpdated := make(map[string]map[int]int64)
	visited := make(map[string]bool)
	vars["lastError"] = ""
	flowSuccess := true
	flowErr := ""

	// Apply any stress-profile initial PoolUpdates into THIS execution's isolated context before Step 1.
	if len(initialPoolUpdates) > 0 {
		if _, _, err := s.applyPoolUpdateEntries(project, initialScopePrefix, initialPoolUpdates, vars, flowPoolOverrides); err != nil {
			flowSuccess = false
			flowErr = err.Error()
		}
	}

	maxSteps := len(flow.Blocks)*3 + 10
	idx := 0
	if !flowSuccess {
		idx = len(flow.Blocks)
	}
	executedCount := 0

	for idx < len(flow.Blocks) {
		if executedCount >= maxSteps {
			flowSuccess = false
			flowErr = "workflow exceeded maximum step jump limit"
			break
		}
		executedCount++
		blk := flow.Blocks[idx]

		if !blk.Enabled || (blk.OncePerRun && visited[blk.ID]) {
			reason := "disabled"
			if blk.Enabled {
				reason = "once"
			}
			appendStep(models.FlowStepTrace{
				SkipReason: reason,
				BlockID:    blk.ID,
				BlockType:  blk.Type,
				Label:      blk.Label,
				APIID:      blk.APIID,
				Status:     "skipped",
			})
			idx++
			continue
		}

		visited[blk.ID] = true
		publish(models.FlowStepTrace{BlockID: blk.ID, BlockType: blk.Type, Label: blk.Label, APIID: blk.APIID, Status: "running"})
		switch strings.ToLower(strings.TrimSpace(blk.Type)) {
		case "api":
			step, rec, err := s.executeAPIBlock(project, blk, envOverride, baseURLOverride, vars, flowResponses, flowPoolOverrides)
			appendStep(step)
			if err != nil {
				flowSuccess = false
				flowErr = err.Error()
				idx = len(flow.Blocks)
				continue
			}
			lastHTTPStatus = rec.StatusCode
			lastRespBody = rec.ResponseBody
			flowResponses[rec.APIID] = rec.ResponseBody
			vars["lastStatus"] = strconv.Itoa(lastHTTPStatus)
			vars["lastError"] = step.Error
			if step.Error == "" && lastHTTPStatus >= 400 {
				vars["lastError"] = fmt.Sprintf("HTTP %d", lastHTTPStatus)
			}
			for k, v := range step.ExtractedVariables {
				vars[k] = v
			}
			if step.Status == "failed" {
				flowSuccess = false
				if flowErr == "" {
					flowErr = step.Error
				}
			}
			idx++

		case "pool_update":
			step, updatedCursors, err := s.executePoolUpdateBlock(project, flow.ID, blk, vars, flowPoolOverrides)
			appendStep(step)
			if len(updatedCursors) > 0 {
				poolSeqUpdated[blk.ID] = updatedCursors
			}
			if err != nil {
				flowSuccess = false
				flowErr = err.Error()
				idx = len(flow.Blocks)
				continue
			}
			idx++

		case "condition":
			step, nextIdx, stop, stopSuccess, stopErr := s.executeConditionBlock(
				blk, idx, lastHTTPStatus, lastRespBody, vars, blockIndexByID,
			)
			appendStep(step)
			if stop {
				if !stopSuccess {
					flowSuccess = false
					flowErr = stopErr
				}
				idx = len(flow.Blocks)
				continue
			}
			idx = nextIdx

		default:
			appendStep(models.FlowStepTrace{
				BlockID:   blk.ID,
				BlockType: blk.Type,
				Label:     blk.Label,
				Status:    "failed",
				Error:     fmt.Sprintf("unsupported block type %q", blk.Type),
			})
			flowSuccess = false
			flowErr = fmt.Sprintf("unsupported block type %q", blk.Type)
			idx = len(flow.Blocks)
		}
	}

	if persistCursors && len(poolSeqUpdated) > 0 && flow.ID != "" && s.flowRepo != nil {
		if persisted, pErr := s.flowRepo.GetFlow(project.ID, flow.ID); pErr == nil && persisted != nil {
			changed := false
			for i := range persisted.Blocks {
				entryCursors, ok := poolSeqUpdated[persisted.Blocks[i].ID]
				if !ok {
					continue
				}
				if len(persisted.Blocks[i].PoolUpdates) > 0 {
					for entryIdx, nextCur := range entryCursors {
						if entryIdx >= 0 && entryIdx < len(persisted.Blocks[i].PoolUpdates) {
							persisted.Blocks[i].PoolUpdates[entryIdx].SeqCurrent = nextCur
							changed = true
						}
					}
				} else if nextCur, hasLegacy := entryCursors[0]; hasLegacy {
					persisted.Blocks[i].PoolSeqCurrent = nextCur
					changed = true
				}
			}
			if changed {
				_ = s.flowRepo.UpsertFlow(persisted)
			}
		}
	}

	result := &models.FlowRunResult{
		RunID:          runID,
		ScenarioName:   scenarioName,
		ProjectID:      project.ID,
		FlowID:         flow.ID,
		FlowName:       flow.Name,
		BaseURL:        resolvedBaseURL,
		Success:        flowSuccess,
		TotalLatencyMs: time.Since(started).Milliseconds(),
		InputOverrides: cleanOverrides,
		FinalVariables: redactStringMap(vars),
		Steps:          steps,
		Error:          flowErr,
		ExecutedAt:     time.Now().UTC().Format(time.RFC3339Nano),
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "flow.execute", map[string]any{
			"projectId":  project.ID,
			"flowId":     flow.ID,
			"scenario":   scenarioName,
			"success":    result.Success,
			"stepsCount": len(result.Steps),
			"latencyMs":  result.TotalLatencyMs,
		})
		if !result.Success {
			s.logger.WriteFailureSnapshot("flow.execute", project.ID, resolvedBaseURL, errors.New(flowErr), map[string]any{
				"flowId": flow.ID,
				"steps":  result.Steps,
			})
		}
	}

	// Persist standard QA workflow runs (skip concurrent stress VU runs where persistCursors == false).
	if persistCursors && s.flowRepo != nil {
		_ = s.flowRepo.SaveFlowRun(result)
	}

	return result, nil
}

// ListFlowRuns returns recent persisted QA workflow execution summaries for projectID (optionally filtered by flowID).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ListFlowRuns(projectID, flowID string, limit int) ([]models.FlowRunSummary, error) {
	return s.flowRepo.ListFlowRuns(models.SlugifyName(projectID), models.SlugifyName(flowID), limit)
}

// GetFlowRun hydrates a complete persisted FlowRunResult by runID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) GetFlowRun(projectID, runID string) (*models.FlowRunResult, error) {
	return s.flowRepo.GetFlowRun(models.SlugifyName(projectID), strings.TrimSpace(runID))
}

// GetFlowAnalytics returns persisted run KPIs, history, and most-failing API rankings for a flow (or whole project when flowID is empty).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) GetFlowAnalytics(projectID, flowID string) (*models.FlowHistoryAnalytics, error) {
	return s.flowRepo.GetFlowAnalytics(models.SlugifyName(projectID), models.SlugifyName(flowID))
}

// GetLatestQAAPIIssues returns currently failing APIs from the latest persisted QA run of each active flow in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) GetLatestQAAPIIssues(projectID string) ([]models.QAAPIIssue, error) {
	return s.flowRepo.GetLatestQAAPIIssues(models.SlugifyName(projectID))
}

// normalizeBlockPoolUpdates converts legacy single-pool block fields into a unified PoolUpdateEntry slice.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func normalizeBlockPoolUpdates(blk models.FlowBlock) []models.PoolUpdateEntry {
	if len(blk.PoolUpdates) > 0 {
		return blk.PoolUpdates
	}
	if strings.TrimSpace(blk.PoolID) == "" {
		return nil
	}
	return []models.PoolUpdateEntry{{
		ID:         "legacy-0",
		TargetType: "pool",
		PoolID:     blk.PoolID,
		Mode:       blk.PoolMode,
		Value:      blk.PoolValue,
		SeqPrefix:  blk.PoolSeqPrefix,
		SeqStart:   blk.PoolSeqStart,
		SeqCurrent: blk.PoolSeqCurrent,
		SeqDigits:  blk.PoolSeqDigits,
	}}
}

// applyPoolUpdateEntries evaluates one or more Pool/Variable propagation entries strictly in memory inside the current run's isolated maps.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) applyPoolUpdateEntries(
	project *models.Project,
	scopePrefix string,
	entries []models.PoolUpdateEntry,
	vars map[string]string,
	flowPoolOverrides map[string]string,
) (map[string]string, map[int]int64, error) {
	applied := make(map[string]string, len(entries))
	updatedCursors := make(map[int]int64)

	for idx, entry := range entries {
		targetType := strings.ToLower(strings.TrimSpace(entry.TargetType))
		if targetType != "variable" {
			targetType = "pool"
		}

		var matchedPool *models.VariablePool
		if targetType == "pool" {
			poolID := strings.TrimSpace(entry.PoolID)
			if poolID == "" {
				// Skip empty pool reference gracefully so incomplete or deleted entries never break flow runs.
				continue
			}
			for i := range project.Pools {
				if strings.TrimSpace(project.Pools[i].ID) == poolID {
					matchedPool = &project.Pools[i]
					break
				}
			}
			if matchedPool == nil || matchedPool.DeletedAt != nil {
				label := poolID
				if matchedPool != nil && strings.TrimSpace(matchedPool.Name) != "" {
					label = matchedPool.Name
				}
				applied[label] = "[pool eliminado · omitido]"
				continue
			}
		} else if strings.TrimSpace(entry.VariableName) == "" {
			continue
		}

		mode := strings.ToLower(strings.TrimSpace(entry.Mode))
		entryKey := fmt.Sprintf("%s:%d:%s:%s", scopePrefix, idx, strings.TrimSpace(entry.ID), mode)
		var resolvedVal string

		switch mode {
		case "pool_sequential":
			if matchedPool == nil || len(matchedPool.Values) == 0 {
				return applied, updatedCursors, errors.New("selected variable pool has no values for sequential rotation")
			}
			usedIdx, nextIdx := s.nextEntrySequence(entryKey, entry.SeqStart, entry.SeqCurrent, mode)
			pos := int(usedIdx % int64(len(matchedPool.Values)))
			if pos < 0 {
				pos += len(matchedPool.Values)
			}
			resolvedVal = matchedPool.Values[pos]
			updatedCursors[idx] = nextIdx

		case "counter":
			usedNum, nextNum := s.nextEntrySequence(entryKey, entry.SeqStart, entry.SeqCurrent, mode)
			numStr := strconv.FormatInt(usedNum, 10)
			if entry.SeqDigits > 0 && usedNum >= 0 {
				numStr = fmt.Sprintf("%0*d", entry.SeqDigits, usedNum)
			}
			prefix := InterpolateTemplate(entry.SeqPrefix, vars)
			resolvedVal = prefix + numStr
			updatedCursors[idx] = nextNum

		case "pool_generate":
			if matchedPool == nil {
				return applied, updatedCursors, errors.New("pool_generate requires a target variable pool")
			}
			if matchedPool.Generator != nil && strings.TrimSpace(matchedPool.Generator.Mode) != "" &&
				!strings.EqualFold(strings.TrimSpace(matchedPool.Generator.Mode), "none") {
				var seqHint int64
				if strings.EqualFold(strings.TrimSpace(matchedPool.Generator.Mode), "sequential") {
					usedNum, nextNum := s.nextEntrySequence(entryKey, matchedPool.Generator.SeqStart, entry.SeqCurrent, "counter")
					seqHint = usedNum
					updatedCursors[idx] = nextNum
				}
				resolvedVal = GeneratePoolDynamicValue(matchedPool.Generator, seqHint)
			} else if len(matchedPool.Values) > 0 {
				usedIdx, nextIdx := s.nextEntrySequence(entryKey, 0, entry.SeqCurrent, "pool_sequential")
				resolvedVal = matchedPool.Values[int(usedIdx%int64(len(matchedPool.Values)))]
				updatedCursors[idx] = nextIdx
			} else {
				resolvedVal = matchedPool.ActiveValue
			}

		case "random_numeric", "random_alphanumeric", "timestamp_rrn", "date_formatted", "device_serial", "device_model", "emv_tlv", "js_script":
			var adv models.SchemaFieldAdvanced
			if entry.Generator != nil {
				adv = *entry.Generator
			}
			adv.Mode = mode
			if adv.Prefix != "" {
				adv.Prefix = InterpolateTemplate(adv.Prefix, vars)
			} else if entry.SeqPrefix != "" {
				adv.Prefix = InterpolateTemplate(entry.SeqPrefix, vars)
			}
			if adv.Length <= 0 && entry.SeqDigits > 0 {
				adv.Length = entry.SeqDigits
			}
			resolvedVal = GeneratePoolDynamicValue(&adv, 0)

		default:
			resolvedVal = InterpolateTemplate(entry.Value, vars)
		}

		if targetType == "pool" {
			flowPoolOverrides[matchedPool.ID] = resolvedVal
			vars["pool."+matchedPool.ID] = resolvedVal
			poolLabel := strings.TrimSpace(matchedPool.Name)
			if poolLabel == "" {
				poolLabel = matchedPool.ID
			}
			applied[poolLabel] = resolvedVal
		} else {
			varName := strings.TrimSpace(entry.VariableName)
			vars[varName] = resolvedVal
			applied["{{"+varName+"}}"] = resolvedVal
		}
	}

	return applied, updatedCursors, nil
}

// executePoolUpdateBlock overrides one or more Variable Pools and/or flow variables strictly in memory for downstream blocks in the current flow run.
// It never writes to SQLite project pools or mutates saved API definitions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) executePoolUpdateBlock(
	project *models.Project,
	flowID string,
	blk models.FlowBlock,
	vars map[string]string,
	flowPoolOverrides map[string]string,
) (models.FlowStepTrace, map[int]int64, error) {
	trace := models.FlowStepTrace{
		BlockID:            blk.ID,
		BlockType:          "pool_update",
		Label:              blk.Label,
		ExtractedVariables: map[string]string{},
	}

	entries := normalizeBlockPoolUpdates(blk)
	if len(entries) == 0 {
		trace.Status = "failed"
		trace.Error = "at least one pool or variable propagation entry is required"
		return trace, nil, errors.New(trace.Error)
	}

	scopePrefix := fmt.Sprintf("%s:%s:%s", project.ID, flowID, blk.ID)
	applied, updatedCursors, err := s.applyPoolUpdateEntries(project, scopePrefix, entries, vars, flowPoolOverrides)
	trace.ExtractedVariables = applied
	if err != nil {
		trace.Status = "failed"
		trace.Error = err.Error()
		return trace, updatedCursors, err
	}

	trace.Status = "passed"
	return trace, updatedCursors, nil
}

// projectWithPoolOverrides returns a shallow copy of project with flow-scoped pool values applied only in memory.
// Overridden pools switch to list mode in the cloned slice so every downstream API block in this run receives the exact propagated value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func projectWithPoolOverrides(project *models.Project, overrides map[string]string) *models.Project {
	if project == nil || len(overrides) == 0 || len(project.Pools) == 0 {
		return project
	}
	clonedProject := *project
	clonedPools := make([]models.VariablePool, len(project.Pools))
	copy(clonedPools, project.Pools)
	for i := range clonedPools {
		if val, ok := overrides[strings.TrimSpace(clonedPools[i].ID)]; ok {
			clonedPools[i].PoolType = "list"
			clonedPools[i].ActiveValue = val
		}
	}
	clonedProject.Pools = clonedPools
	return &clonedProject
}

// executeAPIBlock resolves the referenced API template, applies overrides/variables, executes HTTP, and extracts outputs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) executeAPIBlock(
	project *models.Project,
	blk models.FlowBlock,
	envOverride string,
	baseURLOverride string,
	vars map[string]string,
	flowResponses map[string]string,
	flowPoolOverrides map[string]string,
) (models.FlowStepTrace, *models.ExecutionRecord, error) {
	trace := models.FlowStepTrace{
		BlockID:            blk.ID,
		BlockType:          "api",
		Label:              blk.Label,
		APIID:              blk.APIID,
		ExtractedVariables: map[string]string{},
	}

	apiDef, err := s.apiRepo.GetAPI(project.ID, models.SlugifyName(blk.APIID))
	if err != nil {
		trace.Status = "failed"
		trace.Error = fmt.Sprintf("referenced API %q not found: %v", blk.APIID, err)
		return trace, nil, errors.New(trace.Error)
	}

	// Build an isolated copy of the API template so runtime overrides never mutate persisted API records.
	execAPI := *apiDef
	execAPI.Headers = append([]models.KeyValueItem{}, apiDef.Headers...)
	execAPI.QueryParams = append([]models.KeyValueItem{}, apiDef.QueryParams...)

	for k, v := range blk.HeaderOverrides {
		execAPI.Headers = upsertKV(execAPI.Headers, k, InterpolateTemplate(v, vars))
	}
	for k, v := range blk.QueryOverrides {
		execAPI.QueryParams = upsertKV(execAPI.QueryParams, k, InterpolateTemplate(v, vars))
	}

	execAPI.Path = InterpolateTemplate(execAPI.Path, vars)
	for i := range execAPI.Headers {
		execAPI.Headers[i].Value = InterpolateTemplate(execAPI.Headers[i].Value, vars)
	}
	for i := range execAPI.QueryParams {
		execAPI.QueryParams[i].Value = InterpolateTemplate(execAPI.QueryParams[i].Value, vars)
	}

	interpolatedBody := InterpolateTemplate(execAPI.RawBody, vars)
	if len(blk.BodyOverrides) > 0 {
		interpolatedBody = applyFlowBodyOverrides(interpolatedBody, blk.BodyOverrides, vars)
		// An explicit block override takes precedence over generators bound to the same field.
		execAPI.Schema = append([]models.SchemaFieldDef(nil), apiDef.Schema...)
		for i := range execAPI.Schema {
			if _, overridden := blk.BodyOverrides[execAPI.Schema[i].Path]; overridden {
				execAPI.Schema[i].Advanced = nil
			}
		}
	}
	execAPI.RawBody = interpolatedBody

	execProject := projectWithPoolOverrides(project, flowPoolOverrides)
	rec, err := s.apiSvc.executeDefinition(execProject, &execAPI, envOverride, baseURLOverride, flowResponses)
	if err != nil {
		trace.Status = "failed"
		trace.Error = err.Error()
		return trace, nil, err
	}

	trace.ExecutionID = rec.ID
	trace.HTTPStatus = rec.StatusCode
	trace.LatencyMs = rec.LatencyMs
	trace.ResolvedURL = rec.ResolvedURL
	if len(rec.ResponseBody) > 400 {
		trace.ResponseSnippet = rec.ResponseBody[:400] + "..."
	} else {
		trace.ResponseSnippet = rec.ResponseBody
	}

	for _, ext := range blk.Extractors {
		varName := strings.TrimSpace(ext.VariableName)
		if varName == "" || strings.TrimSpace(ext.JSONPath) == "" {
			continue
		}
		if val, ok := ExtractJSONPathString(rec.ResponseBody, ext.JSONPath); ok {
			trace.ExtractedVariables[varName] = val
		}
	}

	if rec.Error != "" {
		trace.Status = "failed"
		trace.Error = rec.Error
	} else if !rec.AssertionsPass {
		trace.Status = "failed"
		trace.Error = fmt.Sprintf("API %q assertions failed (HTTP %d)", execAPI.Name, rec.StatusCode)
	} else {
		trace.Status = "passed"
	}

	return trace, rec, nil
}

// executeConditionBlock evaluates a visual If/Else rule and determines the next step index or early stop.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) executeConditionBlock(
	blk models.FlowBlock,
	currentIdx int,
	lastHTTPStatus int,
	lastRespBody string,
	vars map[string]string,
	blockIndexByID map[string]int,
) (models.FlowStepTrace, int, bool, bool, string) {
	trace := models.FlowStepTrace{
		BlockID:   blk.ID,
		BlockType: "condition",
		Label:     blk.Label,
		Status:    "passed",
	}

	if blk.Condition == nil {
		return trace, currentIdx + 1, false, true, ""
	}
	cond := blk.Condition

	leftVal := resolveConditionOperand(cond.LeftOperand, lastHTTPStatus, lastRespBody, vars)
	rightVal := InterpolateTemplate(cond.RightValue, vars)
	matched := evaluateConditionOp(leftVal, cond.Operator, rightVal)
	trace.ConditionResult = &matched

	action := strings.TrimSpace(cond.OnFalse)
	if matched {
		action = strings.TrimSpace(cond.OnTrue)
	}
	if action == "" {
		action = "continue"
	}
	trace.BranchAction = action

	switch {
	case action == "continue":
		return trace, currentIdx + 1, false, true, ""
	case action == "stop_success":
		return trace, currentIdx + 1, true, true, ""
	case action == "stop_fail":
		trace.Status = "failed"
		reason := fmt.Sprintf("condition %q triggered stop_fail (left=%q %s right=%q)", blk.Label, leftVal, cond.Operator, rightVal)
		trace.Error = reason
		return trace, currentIdx + 1, true, false, reason
	case strings.HasPrefix(action, "jump:"):
		targetID := strings.TrimPrefix(action, "jump:")
		if nextIdx, ok := blockIndexByID[targetID]; ok {
			return trace, nextIdx, false, true, ""
		}
		trace.Status = "failed"
		reason := fmt.Sprintf("jump target block %q not found", targetID)
		trace.Error = reason
		return trace, currentIdx + 1, true, false, reason
	default:
		return trace, currentIdx + 1, false, true, ""
	}
}

// ExecuteBatch runs a workflow sequentially across multiple parameter scenario rows and summarizes pass/fail.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ExecuteBatch(
	projectID string,
	flowID string,
	envOverride string,
	baseURLOverride string,
	scenarios []models.BatchScenarioRow,
	progress ...func(models.FlowProgress),
) (*models.FlowBatchRunResult, error) {
	projID := models.SlugifyName(projectID)
	project, err := s.projectRepo.GetProjectByID(projID)
	if err != nil {
		return nil, err
	}
	flow, err := s.GetFlow(projID, flowID)
	if err != nil {
		return nil, err
	}
	if len(scenarios) == 0 {
		scenarios = flow.BatchScenarios
	}

	batch := &models.FlowBatchRunResult{
		ProjectID:  project.ID,
		FlowID:     flow.ID,
		FlowName:   flow.Name,
		Results:    make([]models.FlowRunResult, 0, len(scenarios)),
		ExecutedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}

	for idx, row := range scenarios {
		if !row.Enabled {
			continue
		}
		name := strings.TrimSpace(row.Name)
		if name == "" {
			name = fmt.Sprintf("Case #%d", idx+1)
		}
		runRes, err := s.ExecuteFlowDefinition(project, flow, envOverride, baseURLOverride, row.Variables, name, progress...)
		if err != nil {
			batch.TotalCases++
			batch.FailedCases++
			batch.Results = append(batch.Results, models.FlowRunResult{
				ScenarioName: name,
				ProjectID:    project.ID,
				FlowID:       flow.ID,
				FlowName:     flow.Name,
				Success:      false,
				Error:        err.Error(),
				ExecutedAt:   time.Now().UTC().Format(time.RFC3339Nano),
			})
			continue
		}
		batch.TotalCases++
		if runRes.Success {
			batch.PassedCases++
		} else {
			batch.FailedCases++
		}
		batch.Results = append(batch.Results, *runRes)
	}

	return batch, nil
}

// ParseBatchScenarios parses a JSON array of variable objects or CSV table into BatchScenarioRow items.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func ParseBatchScenarios(raw string) ([]models.BatchScenarioRow, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("batch scenario input is empty")
	}
	if strings.HasPrefix(trimmed, "[") {
		var rows []map[string]any
		if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
			return nil, fmt.Errorf("parse json batch scenarios: %w", err)
		}
		out := make([]models.BatchScenarioRow, 0, len(rows))
		for i, r := range rows {
			vars := make(map[string]string, len(r))
			name := fmt.Sprintf("Row %d", i+1)
			for k, v := range r {
				strVal := stringifyJSONValue(v)
				if strings.EqualFold(k, "_name") || strings.EqualFold(k, "scenario") {
					name = strVal
					continue
				}
				vars[k] = strVal
			}
			out = append(out, models.BatchScenarioRow{Name: name, Variables: vars, Enabled: true})
		}
		return out, nil
	}

	reader := csv.NewReader(strings.NewReader(trimmed))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse csv batch scenarios: %w", err)
	}
	if len(records) < 2 {
		return nil, errors.New("csv batch requires header row plus at least one data row")
	}
	headers := records[0]
	out := make([]models.BatchScenarioRow, 0, len(records)-1)
	for i := 1; i < len(records); i++ {
		vars := make(map[string]string, len(headers))
		name := fmt.Sprintf("Case %d", i)
		for colIdx, h := range headers {
			if colIdx >= len(records[i]) {
				continue
			}
			key := strings.TrimSpace(h)
			val := strings.TrimSpace(records[i][colIdx])
			if strings.EqualFold(key, "scenario") || strings.EqualFold(key, "_name") {
				if val != "" {
					name = val
				}
				continue
			}
			if key != "" {
				vars[key] = val
			}
		}
		out = append(out, models.BatchScenarioRow{Name: name, Variables: vars, Enabled: true})
	}
	return out, nil
}

// ExportFlowJSON serializes a workflow as lpost.flow v1 JSON, optionally embedding referenced API definitions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ExportFlowJSON(projectID, flowID string, includeAPIs bool) (string, error) {
	flow, err := s.GetFlow(projectID, flowID)
	if err != nil {
		return "", err
	}

	var embedded []models.APIDefinition
	if includeAPIs {
		seen := map[string]bool{}
		for _, blk := range flow.Blocks {
			if blk.Type != "api" || blk.APIID == "" || seen[blk.APIID] {
				continue
			}
			seen[blk.APIID] = true
			if apiDef, gErr := s.apiRepo.GetAPI(flow.ProjectID, models.SlugifyName(blk.APIID)); gErr == nil {
				embedded = append(embedded, *apiDef)
			}
		}
	}

	bundle := models.FlowExportBundle{
		Kind:          models.KindFlow,
		SchemaVersion: models.SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		Flow:          *flow,
		EmbeddedAPIs:  embedded,
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ImportFlowJSON imports an lpost.flow v1 bundle, auto-upserting any embedded APIs and applying upsert/copy mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) ImportFlowJSON(projectID, rawJSON string, mode models.ImportMode) (*models.FlowImportResult, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	if mode == "" {
		mode = models.ImportModeUpsert
	}

	var bundle models.FlowExportBundle
	if err := json.Unmarshal([]byte(rawJSON), &bundle); err != nil {
		return nil, fmt.Errorf("parse lpost.flow json: %w", err)
	}
	if bundle.Kind != models.KindFlow {
		return nil, fmt.Errorf("unsupported bundle kind %q: expected %q", bundle.Kind, models.KindFlow)
	}
	if bundle.SchemaVersion != models.SchemaVersion {
		return nil, fmt.Errorf("unsupported schemaVersion %d", bundle.SchemaVersion)
	}

	upsertedAPIs := 0
	for _, apiDef := range bundle.EmbeddedAPIs {
		apiCopy := apiDef
		apiCopy.ProjectID = projID
		if apiCopy.ID == "" {
			apiCopy.ID = models.SlugifyName(apiCopy.Name)
		}
		if apiCopy.ID == "" {
			continue
		}
		if err := s.apiRepo.UpsertAPI(&apiCopy); err != nil {
			return nil, err
		}
		upsertedAPIs++
	}

	flowName := strings.TrimSpace(bundle.Flow.Name)
	if flowName == "" {
		flowName = strings.TrimSpace(bundle.Flow.ID)
	}
	flowID := models.SlugifyName(flowName)
	if flowID == "" {
		return nil, errors.New("imported flow must have a valid name or id")
	}

	exists, err := s.flowRepo.FlowExists(projID, flowID)
	if err != nil {
		return nil, err
	}

	action := "created"
	if exists {
		if mode == models.ImportModeCopy {
			flowID, flowName, err = s.allocateCopyFlowName(projID, flowID, flowName)
			if err != nil {
				return nil, err
			}
			action = "copied"
		} else {
			action = "updated"
		}
	}

	target := bundle.Flow
	target.ProjectID = projID
	target.ID = flowID
	target.Name = flowName
	if err := s.flowRepo.UpsertFlow(&target); err != nil {
		return nil, err
	}
	saved, err := s.flowRepo.GetFlow(projID, flowID)
	if err != nil {
		return nil, err
	}
	return &models.FlowImportResult{
		Action:           action,
		FlowID:           saved.ID,
		UpsertedAPICount: upsertedAPIs,
		Flow:             *saved,
	}, nil
}

// allocateCopyFlowName appends -copy suffixes until a unique flow ID within projectID is found.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *FlowService) allocateCopyFlowName(projectID, baseID, baseName string) (string, string, error) {
	candID := baseID + "-copy"
	candName := baseName + " Copy"
	for i := 2; ; i++ {
		exists, err := s.flowRepo.FlowExists(projectID, candID)
		if err != nil {
			return "", "", err
		}
		if !exists {
			return candID, candName, nil
		}
		candID = fmt.Sprintf("%s-copy-%d", baseID, i)
		candName = fmt.Sprintf("%s Copy %d", baseName, i)
	}
}

// resolveConditionOperand extracts a runtime string for status, JSONPath, or variable operands.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func resolveConditionOperand(operand string, lastHTTPStatus int, lastRespBody string, vars map[string]string) string {
	trimmed := strings.TrimSpace(operand)
	if strings.EqualFold(trimmed, "status") || strings.EqualFold(trimmed, "{{status}}") {
		return strconv.Itoa(lastHTTPStatus)
	}
	if strings.HasPrefix(trimmed, "$.") {
		if val, ok := ExtractJSONPathString(lastRespBody, trimmed); ok {
			return val
		}
		return ""
	}
	if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && strings.Count(trimmed, "{{") == 1 {
		name := trimmed[2 : len(trimmed)-2]
		if !strings.ContainsAny(name, "{}") {
			return vars[strings.TrimSpace(name)]
		}
	}
	if strings.Contains(trimmed, "{{") {
		return InterpolateTemplate(trimmed, vars)
	}
	if val, ok := vars[trimmed]; ok {
		return val
	}
	return trimmed
}

// evaluateConditionOp evaluates visual conditional operators cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func evaluateConditionOp(left, op, right string) bool {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "eq", "==":
		return left == right
	case "neq", "!=":
		return left != right
	case "contains":
		return strings.Contains(left, right)
	case "not_empty":
		return strings.TrimSpace(left) != ""
	case "empty":
		return strings.TrimSpace(left) == ""
	case "gt", ">":
		lf, lErr := strconv.ParseFloat(left, 64)
		rf, rErr := strconv.ParseFloat(right, 64)
		return lErr == nil && rErr == nil && lf > rf
	case "lt", "<":
		lf, lErr := strconv.ParseFloat(left, 64)
		rf, rErr := strconv.ParseFloat(right, 64)
		return lErr == nil && rErr == nil && lf < rf
	default:
		return false
	}
}

// applyFlowBodyOverrides keeps bare response references intact while editing JSON.
func applyFlowBodyOverrides(rawBody string, overrides, vars map[string]string) string {
	if !responseReference.MatchString(rawBody) {
		return applyJSONOverrides(rawBody, overrides, vars)
	}

	type placeholder struct {
		token     string
		reference string
		quoted    bool
	}
	prefix := fmt.Sprintf("__lpost_response_%d_", atomic.AddUint64(&executionIDSeq, 1))
	for strings.Contains(rawBody, prefix) {
		prefix += "_"
	}
	references := make([]placeholder, 0)
	editable := replaceResponseJSON(rawBody, func(ref string, quoted bool) any {
		token := fmt.Sprintf("%s%d__", prefix, len(references))
		references = append(references, placeholder{token, ref, quoted})
		return token
	})

	updated := applyJSONOverrides(editable, overrides, vars)
	for _, ref := range references {
		if ref.quoted {
			updated = strings.ReplaceAll(updated, ref.token, ref.reference)
		} else {
			updated = strings.ReplaceAll(updated, strconv.Quote(ref.token), ref.reference)
		}
	}
	return updated
}

// applyJSONOverrides sets dot-path JSON fields in rawJSON using interpolated block override values.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func applyJSONOverrides(rawJSON string, overrides map[string]string, vars map[string]string) string {
	obj := map[string]any{}
	if strings.TrimSpace(rawJSON) != "" {
		if err := json.Unmarshal([]byte(rawJSON), &obj); err != nil || obj == nil {
			return rawJSON
		}
	}
	for dotPath, rawVal := range overrides {
		cleanPath := strings.TrimSpace(dotPath)
		if cleanPath == "" {
			continue
		}
		valStr := InterpolateTemplate(rawVal, vars)
		var typedVal any = valStr
		var parsed any
		if err := json.Unmarshal([]byte(valStr), &parsed); err == nil {
			// Preserve numeric/boolean/object JSON literals while keeping plain strings intact.
			switch parsed.(type) {
			case float64, bool, map[string]any, []any:
				typedVal = parsed
			}
		}
		setNestedJSONKey(obj, cleanPath, typedVal)
	}
	out, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return rawJSON
	}
	return string(out)
}

// setNestedJSONKey writes a value into a dot-delimited path within a JSON map.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func setNestedJSONKey(root map[string]any, dotPath string, val any) {
	parts := strings.Split(dotPath, ".")
	curr := root
	for i := 0; i < len(parts)-1; i++ {
		seg := strings.TrimSpace(parts[i])
		if seg == "" {
			continue
		}
		next, ok := curr[seg].(map[string]any)
		if !ok {
			next = map[string]any{}
			curr[seg] = next
		}
		curr = next
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	if last != "" {
		curr[last] = val
	}
}

// upsertKV updates an existing KeyValueItem by key (case-insensitive) or appends a new enabled item.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func upsertKV(items []models.KeyValueItem, key, value string) []models.KeyValueItem {
	for i := range items {
		if strings.EqualFold(items[i].Key, key) {
			items[i].Value = value
			items[i].Enabled = true
			return items
		}
	}
	return append(items, models.KeyValueItem{Key: key, Value: value, Enabled: true})
}

// redactStringMap masks sensitive variable keys before returning final workflow traces.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func redactStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		if isSensitiveKey(strings.ToLower(k)) {
			out[k] = "[REDACTED]"
		} else {
			out[k] = v
		}
	}
	return out
}
