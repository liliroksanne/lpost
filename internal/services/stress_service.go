// Package services implements the Phase 4 Go concurrent load/stress runner with dynamic device variable injection and real-time metrics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
)

// StressService manages stress profile CRUD, concurrent goroutine load execution, dynamic device pools, and lpost.stress portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressService struct {
	stressRepo  *repositories.StressRepository
	apiRepo     *repositories.APIRepository
	flowRepo    *repositories.FlowRepository
	projectRepo *repositories.ProjectRepository
	apiSvc      *APIService
	flowSvc     *FlowService
	logger      *LoggerService

	cancelMu     sync.Mutex
	activeCancel context.CancelFunc
}

// NewStressService constructs a StressService wired to Phase 2 API execution and Phase 3 Flow execution.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewStressService(
	stressRepo *repositories.StressRepository,
	apiRepo *repositories.APIRepository,
	flowRepo *repositories.FlowRepository,
	projectRepo *repositories.ProjectRepository,
	apiSvc *APIService,
	flowSvc *FlowService,
	logger *LoggerService,
) *StressService {
	return &StressService{
		stressRepo:  stressRepo,
		apiRepo:     apiRepo,
		flowRepo:    flowRepo,
		projectRepo: projectRepo,
		apiSvc:      apiSvc,
		flowSvc:     flowSvc,
		logger:      logger,
	}
}

// ListProfiles returns lightweight stress profile headers strictly for projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) ListProfiles(projectID string) ([]models.StressProfileSummary, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	return s.stressRepo.ListStressSummaries(projID)
}

// GetProfile hydrates a single StressProfile from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) GetProfile(projectID, profileID string) (*models.StressProfile, error) {
	return s.stressRepo.GetStressProfile(models.SlugifyName(projectID), models.SlugifyName(profileID))
}

// CreateProfile creates a new stress profile uniquely identified by canonical name-ID inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) CreateProfile(projectID, name, targetType, targetID string) (*models.StressProfile, error) {
	return s.CreateProfileWithVariant(projectID, name, targetType, targetID, "")
}

// CreateProfileWithVariant creates a new stress profile scoped to an optional variant, auto-suffixing canonical ID on cross-variant name reuse.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) CreateProfileWithVariant(projectID, name, targetType, targetID, variant string) (*models.StressProfile, error) {
	projID := models.SlugifyName(projectID)
	cleanName := strings.TrimSpace(name)
	cleanVariant := models.SlugifyName(variant)
	profID := models.SlugifyName(cleanName)
	if projID == "" || profID == "" {
		return nil, errors.New("project id and valid stress profile name are required")
	}
	exists, err := s.stressRepo.StressProfileExists(projID, profID)
	if err != nil {
		return nil, err
	}
	if exists {
		if cleanVariant != "" {
			base := profID + "-" + cleanVariant
			for i := 1; ; i++ {
				cand := base
				if i > 1 {
					cand = fmt.Sprintf("%s-%d", base, i)
				}
				taken, cErr := s.stressRepo.StressProfileExists(projID, cand)
				if cErr != nil {
					return nil, cErr
				}
				if !taken {
					profID = cand
					break
				}
			}
		} else {
			return nil, fmt.Errorf("stress profile %q (%s) already exists in project %q", cleanName, profID, projID)
		}
	}

	if targetType != "api" {
		targetType = "flow"
	}

	prof := &models.StressProfile{
		ID:                 profID,
		ProjectID:          projID,
		Variant:            cleanVariant,
		Name:               cleanName,
		TargetType:         targetType,
		TargetID:           models.SlugifyName(targetID),
		Concurrency:        5,
		Mode:               "iterations",
		TotalIterations:    20,
		DurationSeconds:    10,
		AllocationStrategy: "round_robin",
		DevicePool:         []map[string]string{},
		PoolUpdates:        []models.PoolUpdateEntry{},
	}
	if err := s.stressRepo.UpsertStressProfile(prof); err != nil {
		return nil, err
	}
	return s.stressRepo.GetStressProfile(projID, profID)
}

// SaveProfile persists edits to a stress profile in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) SaveProfile(profile models.StressProfile) (*models.StressProfile, error) {
	projID := models.SlugifyName(profile.ProjectID)
	cleanName := strings.TrimSpace(profile.Name)
	profID := models.SlugifyName(profile.ID)
	if profID == "" {
		profID = models.SlugifyName(cleanName)
	}
	if projID == "" || profID == "" {
		return nil, errors.New("project id and stress profile name are required")
	}
	profile.ProjectID = projID
	profile.ID = profID
	if cleanName == "" {
		profile.Name = profID
	} else {
		profile.Name = cleanName
	}
	if profile.Concurrency < 1 {
		profile.Concurrency = 1
	}
	if profile.TotalIterations < 1 {
		profile.TotalIterations = 1
	}
	if profile.DurationSeconds < 1 {
		profile.DurationSeconds = 5
	}
	if err := s.stressRepo.UpsertStressProfile(&profile); err != nil {
		return nil, err
	}
	return s.stressRepo.GetStressProfile(projID, profID)
}

// DeleteProfile soft-deletes a stress profile from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) DeleteProfile(projectID, profileID string) error {
	return s.stressRepo.SoftDeleteStressProfile(models.SlugifyName(projectID), models.SlugifyName(profileID))
}

// StopActiveRun cancels the currently executing stress test cleanly if one is running.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) StopActiveRun() bool {
	s.cancelMu.Lock()
	defer s.cancelMu.Unlock()
	if s.activeCancel != nil {
		s.activeCancel()
		return true
	}
	return false
}

// ExecuteStress runs a concurrent goroutine load test against an API or Flow, streaming periodic ticks via onTick.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) ExecuteStress(
	parentCtx context.Context,
	profile models.StressProfile,
	onTick func(models.StressMetricsTick),
) (*models.StressRunResult, error) {
	projID := models.SlugifyName(profile.ProjectID)
	project, err := s.projectRepo.GetProjectByID(projID)
	if err != nil {
		return nil, err
	}
	targetID := models.SlugifyName(profile.TargetID)
	if targetID == "" {
		return nil, errors.New("target API or QA flow is required for stress execution")
	}

	targetType := strings.ToLower(strings.TrimSpace(profile.TargetType))
	if targetType != "flow" {
		targetType = "api"
	}

	var apiTemplate *models.APIDefinition
	var flowTemplate *models.FlowDefinition
	if targetType == "api" {
		apiTemplate, err = s.apiRepo.GetAPI(projID, targetID)
		if err != nil {
			return nil, fmt.Errorf("load target api %q: %w", targetID, err)
		}
	} else {
		flowTemplate, err = s.flowRepo.GetFlow(projID, targetID)
		if err != nil {
			return nil, fmt.Errorf("load target flow %q: %w", targetID, err)
		}
	}

	concurrency := profile.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 500 {
		concurrency = 500
	}

	strategy := strings.ToLower(strings.TrimSpace(profile.AllocationStrategy))
	if strategy == "" {
		strategy = "round_robin"
	}
	mode := strings.ToLower(strings.TrimSpace(profile.Mode))
	if mode != "duration" {
		mode = "iterations"
	}

	totalIterations := profile.TotalIterations
	if totalIterations < 1 {
		totalIterations = 10
	}
	if strategy == "unique" && len(profile.DevicePool) > 0 {
		if mode == "iterations" && totalIterations > len(profile.DevicePool) {
			totalIterations = len(profile.DevicePool)
		}
	}

	duration := time.Duration(profile.DurationSeconds) * time.Second
	if duration <= 0 {
		duration = 5 * time.Second
	}

	if parentCtx == nil {
		parentCtx = context.Background()
	}
	var ctx context.Context
	var cancel context.CancelFunc
	if mode == "duration" {
		ctx, cancel = context.WithTimeout(parentCtx, duration)
	} else {
		ctx, cancel = context.WithCancel(parentCtx)
	}
	defer cancel()

	s.cancelMu.Lock()
	s.activeCancel = cancel
	s.cancelMu.Unlock()
	defer func() {
		s.cancelMu.Lock()
		s.activeCancel = nil
		s.cancelMu.Unlock()
	}()

	runID := fmt.Sprintf("stress-%d-%d", time.Now().UTC().UnixNano(), atomic.AddUint64(&executionIDSeq, 1))
	_, resolvedBaseURL, _ := s.apiSvc.resolveRuntimeEnv(project, profile.EnvOverride, profile.BaseURLOverride)

	var (
		mu             sync.Mutex
		latencies      = make([]int64, 0, 256)
		statusCounts   = make(map[string]int)
		errorBreakdown = make(map[string]int)
		completed      int64
		successCount   int64
		errorCount     int64
		iterCounter    int64
		inFlight       int64
		peakInFlight   int64
		remoteFailures int64
		exchangeLinks  []models.StressExchangeLink
		timeline       = make([]models.StressMetricsTick, 0, 32)
	)

	meter := hostMeter{previous: readHostReading()}
	started := time.Now()

	snapshotTick := func(running bool) models.StressMetricsTick {
		mu.Lock()
		defer mu.Unlock()
		elapsedMs := time.Since(started).Milliseconds()
		secs := time.Since(started).Seconds()
		if secs <= 0.001 {
			secs = 0.001
		}
		avg, _, _, p95, p99 := computeLatencyStats(latencies)
		scCopy := make(map[string]int, len(statusCounts))
		for k, v := range statusCounts {
			scCopy[k] = v
		}
		errCopy := make(map[string]int, len(errorBreakdown))
		for k, v := range errorBreakdown {
			errCopy[k] = v
		}
		return models.StressMetricsTick{
			RunID:          runID,
			Running:        running,
			InFlight:       atomic.LoadInt64(&inFlight),
			ElapsedMs:      elapsedMs,
			Completed:      atomic.LoadInt64(&completed),
			SuccessCount:   atomic.LoadInt64(&successCount),
			ErrorCount:     atomic.LoadInt64(&errorCount),
			RPS:            math.Round((float64(atomic.LoadInt64(&completed))/secs)*100) / 100,
			AvgLatencyMs:   math.Round(avg*100) / 100,
			P95LatencyMs:   math.Round(p95*100) / 100,
			P99LatencyMs:   math.Round(p99*100) / 100,
			StatusCounts:   scCopy,
			ErrorBreakdown: errCopy,
		}
	}

	// Stream real-time metrics ticks while workers run.
	tickerDone := make(chan struct{})
	tickerExited := make(chan struct{})
	go func() {
		defer close(tickerExited)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-tickerDone:
				return
			case <-ticker.C:
				tick := snapshotTick(true)
				tick.Local = meter.snapshot()
				mu.Lock()
				timeline = append(timeline, tick)
				mu.Unlock()
				if onTick != nil {
					onTick(tick)
				}
			}
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if ctx.Err() != nil {
					return
				}
				seqIdx := atomic.AddInt64(&iterCounter, 1) - 1
				if mode == "iterations" && int(seqIdx) >= totalIterations {
					return
				}
				if strategy == "unique" && len(profile.DevicePool) > 0 && int(seqIdx) >= len(profile.DevicePool) {
					return
				}

				deviceVars := selectDeviceRecord(profile.DevicePool, strategy, seqIdx)
				current := atomic.AddInt64(&inFlight, 1)
				for prior := atomic.LoadInt64(&peakInFlight); current > prior; prior = atomic.LoadInt64(&peakInFlight) {
					if atomic.CompareAndSwapInt64(&peakInFlight, prior, current) {
						break
					}
				}
				var (
					iterStart = time.Now()
					ok        bool
					codeKey   string
					errMsg    string
					links     []models.StressExchangeLink
					remote    int64
				)

				if targetType == "api" {
					execAPI := cloneAPIWithDeviceVars(apiTemplate, deviceVars)
					rec, execErr := s.apiSvc.ExecuteDefinition(project, &execAPI, profile.EnvOverride, profile.BaseURLOverride)
					if rec != nil {
						if rec.StatusCode == 429 || rec.StatusCode >= 500 {
							remote++
						}
						links = append(links, models.StressExchangeLink{Iteration: seqIdx + 1, Step: 1, ExecutionID: rec.ID})
					}
					if execErr != nil {
						ok = false
						codeKey = "ERR"
						errMsg = execErr.Error()
					} else if rec.Error != "" {
						ok = false
						codeKey = "ERR"
						errMsg = rec.Error
					} else {
						codeKey = strconv.Itoa(rec.StatusCode)
						ok = rec.StatusCode >= 200 && rec.StatusCode < 400 && rec.AssertionsPass
						if !ok {
							errMsg = fmt.Sprintf("HTTP %d", rec.StatusCode)
						}
					}
				} else {
					stressScopeKey := fmt.Sprintf("stress:%s:%s", runID, profile.ID)
					flowRes, execErr := s.flowSvc.ExecuteFlowIsolatedForStress(
						project,
						flowTemplate,
						profile.EnvOverride,
						profile.BaseURLOverride,
						deviceVars,
						profile.PoolUpdates,
						stressScopeKey,
						fmt.Sprintf("VU-%d", seqIdx+1),
					)
					if flowRes != nil {
						for index, trace := range flowRes.Steps {
							if trace.HTTPStatus == 429 || trace.HTTPStatus >= 500 {
								remote++
							}
							if trace.ExecutionID != "" {
								links = append(links, models.StressExchangeLink{Iteration: seqIdx + 1, Step: index + 1, ExecutionID: trace.ExecutionID})
							}
						}
					}
					if execErr != nil {
						ok = false
						codeKey = "FLOW_ERR"
						errMsg = execErr.Error()
					} else if !flowRes.Success {
						ok = false
						codeKey = "FLOW_FAIL"
						errMsg = flowRes.Error
					} else {
						ok = true
						codeKey = "FLOW_OK"
					}
				}

				latMs := time.Since(iterStart).Milliseconds()
				atomic.AddInt64(&inFlight, -1)
				atomic.AddInt64(&completed, 1)
				if ok {
					atomic.AddInt64(&successCount, 1)
				} else {
					atomic.AddInt64(&errorCount, 1)
				}

				mu.Lock()
				latencies = append(latencies, latMs)
				exchangeLinks = append(exchangeLinks, links...)
				remoteFailures += remote
				statusCounts[codeKey]++
				if errMsg != "" {
					shortErr := errMsg
					if len(shortErr) > 120 {
						shortErr = shortErr[:120] + "..."
					}
					errorBreakdown[shortErr]++
				}
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	close(tickerDone)
	<-tickerExited

	finalTick := snapshotTick(false)
	finalTick.Local = meter.snapshot()
	mu.Lock()
	timeline = append(timeline, finalTick)
	avg, minLat, maxLat, p95, p99 := computeLatencyStats(latencies)
	mu.Unlock()

	if onTick != nil {
		onTick(finalTick)
	}

	wasCancelled := errors.Is(ctx.Err(), context.Canceled)
	result := &models.StressRunResult{
		RunID:              runID,
		ProjectID:          project.ID,
		ProfileID:          profile.ID,
		ProfileName:        profile.Name,
		TargetType:         targetType,
		TargetID:           targetID,
		BaseURL:            resolvedBaseURL,
		Concurrency:        concurrency,
		AllocationStrategy: strategy,
		Cancelled:          wasCancelled,
		PeakInFlight:       atomic.LoadInt64(&peakInFlight),
		RemoteHTTPFailures: remoteFailures,
		ElapsedMs:          finalTick.ElapsedMs,
		Completed:          finalTick.Completed,
		SuccessCount:       finalTick.SuccessCount,
		ErrorCount:         finalTick.ErrorCount,
		RPS:                finalTick.RPS,
		AvgLatencyMs:       math.Round(avg*100) / 100,
		MinLatencyMs:       minLat,
		MaxLatencyMs:       maxLat,
		P95LatencyMs:       math.Round(p95*100) / 100,
		P99LatencyMs:       math.Round(p99*100) / 100,
		StatusCounts:       finalTick.StatusCounts,
		ErrorBreakdown:     finalTick.ErrorBreakdown,
		Timeline:           timeline,
		ExecutedAt:         time.Now().UTC().Format(time.RFC3339Nano),
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "stress.execute", map[string]any{
			"projectId":    project.ID,
			"targetType":   targetType,
			"targetId":     targetID,
			"concurrency":  concurrency,
			"completed":    result.Completed,
			"successCount": result.SuccessCount,
			"errorCount":   result.ErrorCount,
			"rps":          result.RPS,
			"p95Ms":        result.P95LatencyMs,
		})
	}

	if err := s.stressRepo.SaveRun(result, exchangeLinks); err != nil {
		return nil, fmt.Errorf("save stress run: %w", err)
	}
	return result, nil
}

func (s *StressService) ListStressRuns(projectID, profileID string, offset int) ([]models.StressRunSummary, error) {
	return s.stressRepo.ListRuns(models.SlugifyName(projectID), models.SlugifyName(profileID), offset)
}

func (s *StressService) GetStressRun(projectID, runID string) (*models.StressRunResult, error) {
	return s.stressRepo.GetRun(models.SlugifyName(projectID), runID)
}

func (s *StressService) ListStressExchanges(projectID, runID string, offset int) ([]models.StressExchange, error) {
	return s.stressRepo.ListRunExchanges(models.SlugifyName(projectID), runID, offset)
}

// ParseDevicePool parses a JSON array, CSV table, or newline-delimited list of device IDs into dataset rows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func ParseDevicePool(raw string) ([]map[string]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("device pool input is empty")
	}

	if strings.HasPrefix(trimmed, "[") {
		var rows []map[string]any
		if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
			// Also support simple JSON string array ["DEV-1", "DEV-2"].
			var strList []string
			if sErr := json.Unmarshal([]byte(trimmed), &strList); sErr != nil {
				return nil, fmt.Errorf("parse json device pool: %w", err)
			}
			out := make([]map[string]string, 0, len(strList))
			for _, id := range strList {
				if strings.TrimSpace(id) != "" {
					out = append(out, map[string]string{"deviceId": strings.TrimSpace(id)})
				}
			}
			return out, nil
		}
		out := make([]map[string]string, 0, len(rows))
		for _, r := range rows {
			m := make(map[string]string, len(r))
			for k, v := range r {
				m[strings.TrimSpace(k)] = stringifyJSONValue(v)
			}
			if len(m) > 0 {
				out = append(out, m)
			}
		}
		return out, nil
	}

	// CSV with header row when commas are present.
	if strings.Contains(trimmed, ",") {
		reader := csv.NewReader(strings.NewReader(trimmed))
		records, err := reader.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("parse csv device pool: %w", err)
		}
		if len(records) < 2 {
			return nil, errors.New("csv device pool requires a header row plus at least one data row")
		}
		headers := records[0]
		out := make([]map[string]string, 0, len(records)-1)
		for i := 1; i < len(records); i++ {
			m := make(map[string]string, len(headers))
			for colIdx, h := range headers {
				if colIdx < len(records[i]) {
					key := strings.TrimSpace(h)
					if key != "" {
						m[key] = strings.TrimSpace(records[i][colIdx])
					}
				}
			}
			if len(m) > 0 {
				out = append(out, m)
			}
		}
		return out, nil
	}

	// Plain newline-separated device IDs.
	lines := strings.Split(trimmed, "\n")
	out := make([]map[string]string, 0, len(lines))
	for _, line := range lines {
		val := strings.TrimSpace(line)
		if val != "" {
			out = append(out, map[string]string{"deviceId": val})
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no device entries found")
	}
	return out, nil
}

// ExportStressJSON serializes a stress profile as a portable lpost.stress v1 JSON artifact.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) ExportStressJSON(projectID, profileID string) (string, error) {
	prof, err := s.GetProfile(projectID, profileID)
	if err != nil {
		return "", err
	}
	bundle := models.StressExportBundle{
		Kind:          models.KindStress,
		SchemaVersion: models.SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		Stress:        *prof,
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ImportStressJSON imports an lpost.stress v1 JSON bundle into projectID using upsert or copy mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) ImportStressJSON(projectID, rawJSON string, mode models.ImportMode) (*models.StressImportResult, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	if mode == "" {
		mode = models.ImportModeUpsert
	}

	var bundle models.StressExportBundle
	if err := json.Unmarshal([]byte(rawJSON), &bundle); err != nil {
		return nil, fmt.Errorf("parse lpost.stress json: %w", err)
	}
	if bundle.Kind != models.KindStress {
		return nil, fmt.Errorf("unsupported bundle kind %q: expected %q", bundle.Kind, models.KindStress)
	}
	if bundle.SchemaVersion != models.SchemaVersion {
		return nil, fmt.Errorf("unsupported schemaVersion %d", bundle.SchemaVersion)
	}

	name := strings.TrimSpace(bundle.Stress.Name)
	if name == "" {
		name = strings.TrimSpace(bundle.Stress.ID)
	}
	profID := models.SlugifyName(name)
	if profID == "" {
		return nil, errors.New("imported stress profile must have a valid name or id")
	}

	exists, err := s.stressRepo.StressProfileExists(projID, profID)
	if err != nil {
		return nil, err
	}

	action := "created"
	if exists {
		if mode == models.ImportModeCopy {
			profID, name, err = s.allocateCopyProfileName(projID, profID, name)
			if err != nil {
				return nil, err
			}
			action = "copied"
		} else {
			action = "updated"
		}
	}

	target := bundle.Stress
	target.ProjectID = projID
	target.ID = profID
	target.Name = name
	if err := s.stressRepo.UpsertStressProfile(&target); err != nil {
		return nil, err
	}
	saved, err := s.stressRepo.GetStressProfile(projID, profID)
	if err != nil {
		return nil, err
	}
	return &models.StressImportResult{
		Action:    action,
		ProfileID: saved.ID,
		Profile:   *saved,
	}, nil
}

// allocateCopyProfileName finds an unused -copy suffixed stress profile ID inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) allocateCopyProfileName(projectID, baseID, baseName string) (string, string, error) {
	candID := baseID + "-copy"
	candName := baseName + " Copy"
	for i := 2; ; i++ {
		exists, err := s.stressRepo.StressProfileExists(projectID, candID)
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

// selectDeviceRecord picks one dataset variable record according to round_robin, random, or unique strategy.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func selectDeviceRecord(pool []map[string]string, strategy string, seqIdx int64) map[string]string {
	if len(pool) == 0 {
		return nil
	}
	switch strategy {
	case "random":
		v, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
		if err != nil {
			return pool[0]
		}
		return pool[v.Int64()]
	case "unique":
		if int(seqIdx) < len(pool) {
			return pool[seqIdx]
		}
		return pool[int(seqIdx)%len(pool)]
	default:
		return pool[int(seqIdx)%len(pool)]
	}
}

// cloneAPIWithDeviceVars creates an isolated per-goroutine API copy with device pool variables injected into templates and JSON body.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func cloneAPIWithDeviceVars(src *models.APIDefinition, vars map[string]string) models.APIDefinition {
	cloned := *src
	cloned.Headers = append([]models.KeyValueItem{}, src.Headers...)
	cloned.QueryParams = append([]models.KeyValueItem{}, src.QueryParams...)
	cloned.Assertions = append([]models.AssertionRule{}, src.Assertions...)

	// Deep-copy schema advanced pointers so concurrent workers never race on SeqCurrent mutation.
	if len(src.Schema) > 0 {
		cloned.Schema = make([]models.SchemaFieldDef, len(src.Schema))
		for i, f := range src.Schema {
			fCopy := f
			if f.Advanced != nil {
				advCopy := *f.Advanced
				fCopy.Advanced = &advCopy
			}
			cloned.Schema[i] = fCopy
		}
	}

	if len(vars) == 0 {
		return cloned
	}

	cloned.Path = InterpolateTemplate(cloned.Path, vars)
	for i := range cloned.Headers {
		cloned.Headers[i].Value = InterpolateTemplate(cloned.Headers[i].Value, vars)
	}
	for i := range cloned.QueryParams {
		cloned.QueryParams[i].Value = InterpolateTemplate(cloned.QueryParams[i].Value, vars)
	}
	cloned.RawBody = InterpolateTemplate(cloned.RawBody, vars)
	bodyMappings := make(map[string]string)
	for key, value := range vars {
		if field, ok := strings.CutPrefix(key, "body:"); ok && strings.TrimSpace(field) != "" {
			bodyMappings[strings.TrimSpace(field)] = value
		}
	}

	// Also inject matching JSON attributes directly when rawBody is a JSON object.
	if strings.TrimSpace(cloned.RawBody) != "" {
		var obj map[string]any
		if err := json.Unmarshal([]byte(cloned.RawBody), &obj); err == nil && obj != nil {
			changed := false
			for k, v := range vars {
				if _, exists := obj[k]; exists {
					obj[k] = v
					changed = true
				}
			}
			if changed {
				if raw, mErr := json.Marshal(obj); mErr == nil {
					cloned.RawBody = string(raw)
				}
			}
		}
	}
	if len(bodyMappings) > 0 {
		cloned.RawBody = applyFlowBodyOverrides(cloned.RawBody, bodyMappings, nil)
		for i := range cloned.Schema {
			if _, mapped := bodyMappings[cloned.Schema[i].Path]; mapped {
				cloned.Schema[i].Advanced = nil
			}
		}
	}
	return cloned
}

// computeLatencyStats returns avg, min, max, p95, and p99 latency in milliseconds.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func computeLatencyStats(samples []int64) (avg float64, minVal int64, maxVal int64, p95 float64, p99 float64) {
	if len(samples) == 0 {
		return 0, 0, 0, 0, 0
	}
	sorted := make([]int64, len(samples))
	copy(sorted, samples)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var sum int64
	for _, v := range sorted {
		sum += v
	}
	avg = float64(sum) / float64(len(sorted))
	minVal = sorted[0]
	maxVal = sorted[len(sorted)-1]
	p95 = percentile(sorted, 0.95)
	p99 = percentile(sorted, 0.99)
	return avg, minVal, maxVal, p95, p99
}

// percentile computes nearest-rank percentile from a sorted latency slice.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func percentile(sorted []int64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return float64(sorted[idx])
}
