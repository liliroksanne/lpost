// Package services implements Phase 2 API CRUD, Base URL composition, HTTP execution, history, JSON portability, and Postman v2.1 import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
)

var (
	executionIDSeq     uint64
	unresolvedVarRegex = regexp.MustCompile(`\{\{[^{}]+\}\}`)
)

// APIService orchestrates API definitions, live HTTP runs, assertions, history persistence, and JSON/Postman portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APIService struct {
	mu            sync.RWMutex
	apiRepo       *repositories.APIRepository
	projectRepo   *repositories.ProjectRepository
	projectSvc    *ProjectService
	authSvc       *AuthService
	logger        *LoggerService
	httpClient    *http.Client
	onHTTPWireLog func(models.HTTPWireLog)
}

// NewAPIService wires Phase 2 API execution and persistence services.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewAPIService(
	apiRepo *repositories.APIRepository,
	projectRepo *repositories.ProjectRepository,
	projectSvc *ProjectService,
	authSvc *AuthService,
	logger *LoggerService,
) *APIService {
	return &APIService{
		apiRepo:     apiRepo,
		projectRepo: projectRepo,
		projectSvc:  projectSvc,
		authSvc:     authSvc,
		logger:      logger,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetHTTPClient overrides the HTTP client used for outgoing API requests.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) SetHTTPClient(client *http.Client) {
	if client != nil {
		s.httpClient = client
	}
}

// ClearAuthTokenCache invalidates all cached OAuth2 and JWT tokens held by the underlying AuthService.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ClearAuthTokenCache() {
	if s.authSvc != nil {
		s.authSvc.ClearTokenCache()
	}
}

// SetHTTPWireLogCallback registers a real-time listener receiving outbound HTTP wire details and server responses.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) SetHTTPWireLogCallback(cb func(models.HTTPWireLog)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onHTTPWireLog = cb
}

// emitHTTPWireLog delivers a wire-level diagnostic entry to any registered UI console listener.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) emitHTTPWireLog(entry models.HTTPWireLog) {
	s.mu.RLock()
	cb := s.onHTTPWireLog
	s.mu.RUnlock()
	if cb != nil {
		cb(entry)
	}
}

// ListAPIs returns lightweight sidebar entries strictly for the specified active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ListAPIs(projectID string) ([]models.APISummary, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	return s.apiRepo.ListAPISummaries(projID)
}

// GetAPI hydrates a single API definition from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) GetAPI(projectID, apiID string) (*models.APIDefinition, error) {
	projID := models.SlugifyName(projectID)
	id := models.SlugifyName(apiID)
	if projID == "" || id == "" {
		return nil, errors.New("project id and api id are required")
	}
	return s.apiRepo.GetAPI(projID, id)
}

// CreateAPI creates a new API uniquely identified by normalized name inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) CreateAPI(projectID, name, folder, method, path string) (*models.APIDefinition, error) {
	return s.CreateAPIWithVariant(projectID, name, folder, "", method, path)
}

// CreateAPIWithVariant creates a new API assigned to an optional project variant, suffixing the canonical ID automatically if another variant already uses the base slug.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) CreateAPIWithVariant(projectID, name, folder, variant, method, path string) (*models.APIDefinition, error) {
	projID := models.SlugifyName(projectID)
	cleanName := strings.TrimSpace(name)
	cleanVariant := models.SlugifyName(variant)
	apiID := models.SlugifyName(cleanName)
	if projID == "" || apiID == "" {
		return nil, errors.New("project id and valid api name are required")
	}

	exists, err := s.apiRepo.APIExists(projID, apiID)
	if err != nil {
		return nil, err
	}
	if exists {
		if cleanVariant != "" {
			candidate := apiID + "-" + cleanVariant
			for i := 1; ; i++ {
				checkID := candidate
				if i > 1 {
					checkID = fmt.Sprintf("%s-%d", candidate, i)
				}
				taken, cErr := s.apiRepo.APIExists(projID, checkID)
				if cErr != nil {
					return nil, cErr
				}
				if !taken {
					apiID = checkID
					break
				}
			}
		} else {
			return nil, fmt.Errorf("api %q (%s) already exists in project %q", cleanName, apiID, projID)
		}
	}

	sortOrder, err := s.apiRepo.NextAPISortOrder(projID)
	if err != nil {
		return nil, err
	}

	cleanMethod := strings.ToUpper(strings.TrimSpace(method))
	if cleanMethod == "" {
		cleanMethod = http.MethodGet
	}
	cleanPath := strings.TrimSpace(path)
	if cleanPath == "" {
		cleanPath = "/v1/" + apiID
	}

	api := &models.APIDefinition{
		ID:          apiID,
		ProjectID:   projID,
		Folder:      strings.TrimSpace(folder),
		Variant:     cleanVariant,
		Name:        cleanName,
		Method:      cleanMethod,
		Path:        cleanPath,
		QueryParams: []models.KeyValueItem{},
		Headers: []models.KeyValueItem{
			{Key: "Accept", Value: "application/json", Enabled: true},
			{Key: "Content-Type", Value: "application/json", Enabled: true},
		},
		RawBody: "",
		Schema:  []models.SchemaFieldDef{},
		Auth:    models.AuthConfig{Type: "none"},
		Assertions: []models.AssertionRule{
			{ID: "status-200", Type: "status", Expected: "200", Enabled: true},
		},
		SortOrder: sortOrder,
	}

	if err := s.apiRepo.UpsertAPI(api); err != nil {
		return nil, err
	}
	return s.apiRepo.GetAPI(projID, apiID)
}

// SaveAPI persists updates to an existing or new API definition in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) SaveAPI(api models.APIDefinition) (*models.APIDefinition, error) {
	projID := models.SlugifyName(api.ProjectID)
	cleanName := strings.TrimSpace(api.Name)
	apiID := models.SlugifyName(api.ID)
	if apiID == "" {
		apiID = models.SlugifyName(cleanName)
	}
	if projID == "" || apiID == "" {
		return nil, errors.New("project id and api name are required")
	}

	api.ProjectID = projID
	api.ID = apiID
	if cleanName == "" {
		api.Name = apiID
	} else {
		api.Name = cleanName
	}
	api.Method = strings.ToUpper(strings.TrimSpace(api.Method))
	if api.Method == "" {
		api.Method = http.MethodGet
	}
	api.Folder = strings.TrimSpace(api.Folder)
	api.Path = strings.TrimSpace(api.Path)

	if err := s.apiRepo.UpsertAPI(&api); err != nil {
		return nil, err
	}
	return s.apiRepo.GetAPI(projID, apiID)
}

// DuplicateAPI clones an existing API using a unique -copy canonical name-ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) DuplicateAPI(projectID, apiID string) (*models.APIDefinition, error) {
	src, err := s.GetAPI(projectID, apiID)
	if err != nil {
		return nil, err
	}

	newID, newName, err := s.allocateCopyAPIName(src.ProjectID, src.ID, src.Name)
	if err != nil {
		return nil, err
	}
	sortOrder, _ := s.apiRepo.NextAPISortOrder(src.ProjectID)

	clone := *src
	clone.ID = newID
	clone.Name = newName
	clone.SortOrder = sortOrder
	clone.CreatedAt = ""
	clone.UpdatedAt = ""
	if err := s.apiRepo.UpsertAPI(&clone); err != nil {
		return nil, err
	}
	return s.apiRepo.GetAPI(src.ProjectID, newID)
}

// RenameAPI safely updates an API's display name and canonical name-ID within its project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) RenameAPI(projectID, oldID, newName string) (*models.APIDefinition, error) {
	projID := models.SlugifyName(projectID)
	oldCanonical := models.SlugifyName(oldID)
	cleanNewName := strings.TrimSpace(newName)
	newCanonical := models.SlugifyName(cleanNewName)
	if projID == "" || oldCanonical == "" || newCanonical == "" {
		return nil, errors.New("project id, source api id, and new api name are required")
	}
	if newCanonical != oldCanonical {
		if exists, err := s.apiRepo.APIExists(projID, newCanonical); err == nil && exists {
			if cur, gErr := s.apiRepo.GetAPI(projID, oldCanonical); gErr == nil && strings.TrimSpace(cur.Variant) != "" {
				base := newCanonical + "-" + strings.TrimSpace(cur.Variant)
				for i := 1; ; i++ {
					cand := base
					if i > 1 {
						cand = fmt.Sprintf("%s-%d", base, i)
					}
					if cand == oldCanonical {
						newCanonical = cand
						break
					}
					taken, cErr := s.apiRepo.APIExists(projID, cand)
					if cErr != nil {
						return nil, cErr
					}
					if !taken {
						newCanonical = cand
						break
					}
				}
			}
		}
	}
	if err := s.apiRepo.RenameAPI(projID, oldCanonical, newCanonical, cleanNewName); err != nil {
		return nil, err
	}
	return s.apiRepo.GetAPI(projID, newCanonical)
}

// DeleteAPI soft-deletes an API definition from a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) DeleteAPI(projectID, apiID string) error {
	return s.apiRepo.SoftDeleteAPI(models.SlugifyName(projectID), models.SlugifyName(apiID))
}

// CopySchemaFieldsToAPI upserts schema field definitions (including advanced RRN/random/enum rules) into another API in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) CopySchemaFieldsToAPI(projectID, targetAPIID string, fields []models.SchemaFieldDef) (*models.APIDefinition, error) {
	target, err := s.GetAPI(projectID, targetAPIID)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return nil, errors.New("at least one schema field is required to copy")
	}

	byPath := make(map[string]int, len(target.Schema))
	for i, existing := range target.Schema {
		byPath[strings.TrimSpace(existing.Path)] = i
	}

	for _, incoming := range fields {
		cleanPath := strings.TrimSpace(incoming.Path)
		if cleanPath == "" {
			continue
		}
		incoming.Path = cleanPath
		if idx, exists := byPath[cleanPath]; exists {
			target.Schema[idx] = incoming
		} else {
			byPath[cleanPath] = len(target.Schema)
			target.Schema = append(target.Schema, incoming)
		}
	}

	if err := s.apiRepo.UpsertAPI(target); err != nil {
		return nil, err
	}
	return s.apiRepo.GetAPI(target.ProjectID, target.ID)
}

// PasteAPIDefinition creates a new API inside projectID copying all config (headers, body, schema, auth, assertions) without history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) PasteAPIDefinition(projectID string, source models.APIDefinition, customName string) (*models.APIDefinition, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}

	baseName := strings.TrimSpace(customName)
	if baseName == "" {
		baseName = strings.TrimSpace(source.Name)
	}
	if baseName == "" {
		baseName = "Pasted API"
	}
	targetID := models.SlugifyName(baseName)
	exists, err := s.apiRepo.APIExists(projID, targetID)
	if err != nil {
		return nil, err
	}
	if exists {
		targetID, baseName, err = s.allocateCopyAPIName(projID, targetID, baseName)
		if err != nil {
			return nil, err
		}
	}

	sortOrder, _ := s.apiRepo.NextAPISortOrder(projID)
	pasted := source
	pasted.ProjectID = projID
	pasted.ID = targetID
	pasted.Name = baseName
	pasted.SortOrder = sortOrder
	pasted.CreatedAt = ""
	pasted.UpdatedAt = ""
	if err := s.apiRepo.UpsertAPI(&pasted); err != nil {
		return nil, err
	}
	return s.apiRepo.GetAPI(projID, targetID)
}

// ComposeURL resolves baseUrl + relative path or {{baseUrl}} template and appends enabled query parameters.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func ComposeURL(baseURL, pathTemplate string, queryItems []models.KeyValueItem, vars map[string]string) (string, error) {
	allVars := make(map[string]string, len(vars)+1)
	for k, v := range vars {
		allVars[k] = v
	}
	cleanBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	allVars["baseUrl"] = cleanBase

	rawPath := strings.TrimSpace(InterpolateTemplate(pathTemplate, allVars))
	var combined string
	switch {
	case strings.HasPrefix(strings.ToLower(rawPath), "http://") || strings.HasPrefix(strings.ToLower(rawPath), "https://"):
		combined = rawPath
	case cleanBase != "":
		if rawPath == "" {
			combined = cleanBase
		} else if strings.HasPrefix(rawPath, "/") {
			combined = cleanBase + rawPath
		} else {
			combined = cleanBase + "/" + rawPath
		}
	default:
		combined = rawPath
	}

	if combined == "" {
		return "", errors.New("resolved target URL is empty — define an environment Base URL or full API URL")
	}

	parsed, err := url.Parse(combined)
	if err != nil {
		return "", fmt.Errorf("invalid target URL %q: %w", combined, err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("target URL %q must include scheme and host (e.g. https://...)", combined)
	}

	q := parsed.Query()
	for _, item := range queryItems {
		if !item.Enabled || strings.TrimSpace(item.Key) == "" {
			continue
		}
		q.Set(InterpolateTemplate(item.Key, allVars), InterpolateTemplate(item.Value, allVars))
	}
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

// ExecuteAPI runs an HTTP request using the active or overridden environment Base URL, evaluates assertions, and stores history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ExecuteAPI(projectID, apiID, envOverride, baseURLOverride string) (*models.ExecutionRecord, error) {
	projID := models.SlugifyName(projectID)
	project, err := s.projectRepo.GetProjectByID(projID)
	if err != nil {
		return nil, err
	}
	api, err := s.GetAPI(projID, apiID)
	if err != nil {
		return nil, err
	}

	return s.ExecuteDefinition(project, api, envOverride, baseURLOverride)
}

// ExecuteDefinition executes a live (possibly unsaved) APIDefinition against the active project's Base URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ExecuteDefinition(
	project *models.Project,
	api *models.APIDefinition,
	envOverride string,
	baseURLOverride string,
) (*models.ExecutionRecord, error) {
	return s.executeDefinition(project, api, envOverride, baseURLOverride, nil)
}

func (s *APIService) executeDefinition(
	project *models.Project, api *models.APIDefinition, envOverride, baseURLOverride string, flowResponses map[string]string,
) (*models.ExecutionRecord, error) {
	if project == nil || api == nil {
		return nil, errors.New("project and api definition are required")
	}

	// Apply any linked Variable Pools (global or variant-local) so pool-bound fields always send the pool's active value.
	ApplyVariablePools(api, project.Pools)

	// Apply any schema-level auto-generated fields (random numeric, RRN timestamp, sequential) and persist seq counters.
	// When running inside a QA flow (flowResponses != nil), never overwrite saved API body/overrides with temporary flow values.
	if seqMutated := ApplyAdvancedFieldGenerators(api, false); seqMutated && api.ID != "" {
		if flowResponses != nil {
			if stored, gErr := s.apiRepo.GetAPI(project.ID, api.ID); gErr == nil && stored != nil {
				seqByPath := make(map[string]int64, len(api.Schema))
				for _, sf := range api.Schema {
					if sf.Advanced != nil && strings.EqualFold(strings.TrimSpace(sf.Advanced.Mode), "sequential") {
						seqByPath[sf.Path] = sf.Advanced.SeqCurrent
					}
				}
				for i := range stored.Schema {
					if stored.Schema[i].Advanced != nil {
						if nextSeq, ok := seqByPath[stored.Schema[i].Path]; ok {
							stored.Schema[i].Advanced.SeqCurrent = nextSeq
						}
					}
				}
				_ = s.apiRepo.UpsertAPI(stored)
			}
		} else {
			_ = s.apiRepo.UpsertAPI(api)
		}
	}

	resolvedEnvID, resolvedBaseURL, mergedVars := s.resolveRuntimeEnv(project, envOverride, baseURLOverride)
	emitWire := func(entry models.HTTPWireLog) {
		entry.FromFlow = flowResponses != nil
		s.emitHTTPWireLog(entry)
	}

	if responseReference.MatchString(api.Path) || responseReference.MatchString(api.RawBody) ||
		responseReference.MatchString(api.Auth.Token) || responseReference.MatchString(api.Auth.APIKeyValue) ||
		hasResponseReference(api.Headers) || hasResponseReference(api.QueryParams) {
		resolvedAPI, err := s.resolveResponseReferences(api, resolvedEnvID, resolvedBaseURL, flowResponses)
		if err != nil {
			return nil, err
		}
		api = resolvedAPI
	}

	targetURL, err := ComposeURL(resolvedBaseURL, api.Path, api.QueryParams, mergedVars)
	if err != nil {
		return nil, err
	}
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, err
	}

	reqHeaders := make(map[string]string)
	customHost := ""
	for _, h := range api.Headers {
		key := strings.TrimSpace(InterpolateTemplate(strings.TrimSpace(h.Key), mergedVars))
		if !h.Enabled || key == "" {
			continue
		}
		val := strings.TrimSpace(InterpolateTemplate(h.Value, mergedVars))
		lowerKey := strings.ToLower(key)
		// Strip Postman auto-placeholder values and let net/http compute exact Content-Length / Accept-Encoding safely.
		if strings.HasPrefix(strings.ToLower(val), "<calculated") {
			continue
		}
		if lowerKey == "content-length" || lowerKey == "transfer-encoding" {
			continue
		}
		if lowerKey == "host" {
			customHost = val
			continue
		}
		if lowerKey == "accept-encoding" && strings.Contains(strings.ToLower(val), "br") {
			// Go stdlib auto-handles gzip transparently when Accept-Encoding is managed by Transport.
			continue
		}
		reqHeaders[key] = val
	}

	q := parsedURL.Query()
	effectiveAuth := api.Auth
	// Share token cache across APIs within the same project and environment base URL when credentials match.
	scopeKey := fmt.Sprintf("%s:%s", project.ID, resolvedBaseURL)
	apiAuthType := strings.ToLower(strings.TrimSpace(api.Auth.Type))
	globalAuthType := strings.ToLower(strings.TrimSpace(project.GlobalAuth.Type))
	if apiAuthType == "no_auth" {
		effectiveAuth = models.AuthConfig{Type: "none"}
	} else if (apiAuthType == "" || apiAuthType == "none" || apiAuthType == "inherit") &&
		globalAuthType != "" && globalAuthType != "none" {
		effectiveAuth = project.GlobalAuth
		scopeKey = fmt.Sprintf("%s:%s:__global__", project.ID, resolvedBaseURL)
	}
	authCacheKey, authFromCache, authWarnings, authErr := s.authSvc.ApplyAuthDetailed(effectiveAuth, scopeKey, mergedVars, reqHeaders, q)
	if authErr != nil {
		rec, rErr := s.recordFailedRun(project.ID, api, resolvedEnvID, resolvedBaseURL, targetURL, reqHeaders, "", authErr)
		emitWire(buildWireLog(rec, effectiveAuth.Type, reqHeaders, "", []string{"Error al resolver autenticación (" + effectiveAuth.Type + "): " + authErr.Error()}))
		return rec, rErr
	}
	parsedURL.RawQuery = q.Encode()
	finalURL := parsedURL.String()

	method := strings.ToUpper(strings.TrimSpace(api.Method))
	if method == "" {
		method = http.MethodGet
	}

	reqBody := strings.TrimPrefix(InterpolateTemplate(api.RawBody, mergedVars), "\uFEFF")
	warnings := append([]string(nil), authWarnings...)

	// Postman-parity default headers so JSON endpoints never fail due to missing or blank Content-Type / Accept.
	trimmedBody := strings.TrimSpace(reqBody)
	hasBody := method != http.MethodGet && method != http.MethodHead && trimmedBody != ""
	existingCT := strings.TrimSpace(getHeaderFold(reqHeaders, "Content-Type"))
	if hasBody && existingCT == "" {
		if strings.HasPrefix(trimmedBody, "{") || strings.HasPrefix(trimmedBody, "[") {
			setHeaderFold(reqHeaders, "Content-Type", "application/json")
			warnings = append(warnings, "Auto-header aplicado: Content-Type: application/json (no estaba definido en Headers).")
		}
	}
	if strings.TrimSpace(getHeaderFold(reqHeaders, "Accept")) == "" {
		setHeaderFold(reqHeaders, "Accept", "*/*")
	}
	if strings.TrimSpace(getHeaderFold(reqHeaders, "User-Agent")) == "" {
		setHeaderFold(reqHeaders, "User-Agent", "LPost/"+models.AppVersion)
	}

	// Diagnostic checks surfaced in the bottom HTTP Wire Log console.
	if hasBody && strings.Contains(strings.ToLower(getHeaderFold(reqHeaders, "Content-Type")), "json") {
		if !json.Valid([]byte(reqBody)) {
			warnings = append(warnings, "El body enviado con Content-Type JSON no tiene sintaxis JSON válida.")
		}
	}
	if unresolved := collectUnresolvedVars(finalURL, reqHeaders, reqBody); len(unresolved) > 0 {
		warnings = append(warnings, "Variables sin resolver en la petición: "+strings.Join(unresolved, ", "))
	}

	var bodyReader io.Reader
	var bodyBytes []byte
	if method != http.MethodGet && method != http.MethodHead && reqBody != "" {
		bodyBytes = []byte(reqBody)
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(method, finalURL, bodyReader)
	if err != nil {
		rec, rErr := s.recordFailedRun(project.ID, api, resolvedEnvID, resolvedBaseURL, finalURL, reqHeaders, reqBody, err)
		emitWire(buildWireLog(rec, effectiveAuth.Type, reqHeaders, reqBody, warnings))
		return rec, rErr
	}
	if customHost != "" {
		req.Host = customHost
	}
	if len(bodyBytes) > 0 {
		req.ContentLength = int64(len(bodyBytes))
	}
	for k, v := range reqHeaders {
		req.Header.Set(k, v)
	}
	if req.ContentLength > 0 {
		reqHeaders["Content-Length"] = strconv.FormatInt(req.ContentLength, 10)
	}

	started := time.Now()
	resp, err := s.httpClient.Do(req)
	latency := time.Since(started).Milliseconds()
	if err != nil {
		rec, rErr := s.recordFailedRun(project.ID, api, resolvedEnvID, resolvedBaseURL, finalURL, reqHeaders, reqBody, err)
		emitWire(buildWireLog(rec, effectiveAuth.Type, reqHeaders, reqBody, warnings))
		return rec, rErr
	}

	// If a cached token was rejected early with HTTP 401, invalidate it, refresh once, and retry transparently.
	if resp.StatusCode == http.StatusUnauthorized && authFromCache && authCacheKey != "" {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()

		s.authSvc.InvalidateKey(authCacheKey)
		retryQ := parsedURL.Query()
		if _, _, retryWarn, retryAuthErr := s.authSvc.ApplyAuthDetailed(effectiveAuth, scopeKey, mergedVars, reqHeaders, retryQ); retryAuthErr == nil {
			warnings = append(warnings, retryWarn...)
			warnings = append(warnings, "Token en caché rechazado con HTTP 401; se renovó automáticamente y se reintentó la petición.")
			parsedURL.RawQuery = retryQ.Encode()
			finalURL = parsedURL.String()

			var retryBody io.Reader
			if len(bodyBytes) > 0 {
				retryBody = bytes.NewReader(bodyBytes)
			}
			if retryReq, reqErr := http.NewRequest(method, finalURL, retryBody); reqErr == nil {
				if customHost != "" {
					retryReq.Host = customHost
				}
				if len(bodyBytes) > 0 {
					retryReq.ContentLength = int64(len(bodyBytes))
				}
				for k, v := range reqHeaders {
					if !strings.EqualFold(k, "Content-Length") {
						retryReq.Header.Set(k, v)
					}
				}
				started = time.Now()
				retryResp, doErr := s.httpClient.Do(retryReq)
				latency = time.Since(started).Milliseconds()
				if doErr != nil {
					rec, rErr := s.recordFailedRun(project.ID, api, resolvedEnvID, resolvedBaseURL, finalURL, reqHeaders, reqBody, doErr)
					emitWire(buildWireLog(rec, effectiveAuth.Type, reqHeaders, reqBody, warnings))
					return rec, rErr
				}
				resp = retryResp
			}
		}
	}
	defer resp.Body.Close()

	respBytes, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		rec, rErr := s.recordFailedRun(project.ID, api, resolvedEnvID, resolvedBaseURL, finalURL, reqHeaders, reqBody, readErr)
		emitWire(buildWireLog(rec, effectiveAuth.Type, reqHeaders, reqBody, warnings))
		return rec, rErr
	}

	respHeaders := make(map[string]string, len(resp.Header))
	for k, vals := range resp.Header {
		respHeaders[k] = strings.Join(vals, ", ")
	}

	respBodyStr := string(respBytes)
	assertions, assertionsPass := EvaluateAssertions(api.Assertions, resp.StatusCode, respBodyStr)

	rec := &models.ExecutionRecord{
		ID:              fmt.Sprintf("run-%d-%d", time.Now().UTC().UnixNano(), atomic.AddUint64(&executionIDSeq, 1)),
		ProjectID:       project.ID,
		APIID:           api.ID,
		APIName:         api.Name,
		EnvID:           resolvedEnvID,
		BaseURL:         resolvedBaseURL,
		Method:          method,
		ResolvedURL:     finalURL,
		RequestHeaders:  redactHeaderMap(reqHeaders),
		RequestBody:     reqBody,
		StatusCode:      resp.StatusCode,
		StatusText:      resp.Status,
		LatencyMs:       latency,
		ResponseSize:    int64(len(respBytes)),
		ResponseHeaders: respHeaders,
		ResponseBody:    respBodyStr,
		Assertions:      assertions,
		AssertionsPass:  assertionsPass,
		ExecutedAt:      time.Now().UTC().Format(time.RFC3339Nano),
	}

	if err := s.apiRepo.SaveExecutionRecord(rec); err != nil {
		return nil, err
	}

	emitWire(buildWireLog(rec, effectiveAuth.Type, reqHeaders, reqBody, warnings))

	if s.logger != nil {
		s.logger.LogEvent("info", "api.execute", map[string]any{
			"projectId":      project.ID,
			"apiId":          api.ID,
			"method":         method,
			"resolvedUrl":    finalURL,
			"statusCode":     resp.StatusCode,
			"latencyMs":      latency,
			"assertionsPass": assertionsPass,
		})
		if resp.StatusCode >= 400 || !assertionsPass {
			s.logger.WriteFailureSnapshot("api.http_error", project.ID, resolvedBaseURL, fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status), map[string]any{
				"apiId":           api.ID,
				"apiName":         api.Name,
				"method":          method,
				"resolvedUrl":     finalURL,
				"authType":        effectiveAuth.Type,
				"requestHeaders":  wireSafeHeaderMap(reqHeaders),
				"requestBody":     reqBody,
				"statusCode":      resp.StatusCode,
				"responseHeaders": respHeaders,
				"responseBody":    respBodyStr,
				"assertions":      assertions,
				"warnings":        warnings,
			})
		}
	}

	return rec, nil
}

// recordFailedRun persists a failed request execution into history and emits a reproducible lpost.run snapshot.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) recordFailedRun(
	projectID string,
	api *models.APIDefinition,
	envID, baseURL, resolvedURL string,
	reqHeaders map[string]string,
	reqBody string,
	runErr error,
) (*models.ExecutionRecord, error) {
	rec := &models.ExecutionRecord{
		ID:              fmt.Sprintf("run-%d-%d", time.Now().UTC().UnixNano(), atomic.AddUint64(&executionIDSeq, 1)),
		ProjectID:       projectID,
		APIID:           api.ID,
		APIName:         api.Name,
		EnvID:           envID,
		BaseURL:         baseURL,
		Method:          api.Method,
		ResolvedURL:     resolvedURL,
		RequestHeaders:  redactHeaderMap(reqHeaders),
		RequestBody:     reqBody,
		ResponseHeaders: map[string]string{},
		Assertions:      []models.AssertionResult{},
		AssertionsPass:  false,
		Error:           runErr.Error(),
		ExecutedAt:      time.Now().UTC().Format(time.RFC3339Nano),
	}
	_ = s.apiRepo.SaveExecutionRecord(rec)
	if s.logger != nil {
		s.logger.WriteFailureSnapshot("api.execute", projectID, baseURL, runErr, map[string]any{
			"apiId":          api.ID,
			"apiName":        api.Name,
			"method":         api.Method,
			"resolvedUrl":    resolvedURL,
			"requestHeaders": wireSafeHeaderMap(reqHeaders),
			"requestBody":    reqBody,
		})
	}
	return rec, nil
}

// resolveRuntimeEnv merges project/environment variables and picks the effective Base URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) resolveRuntimeEnv(project *models.Project, envOverride, baseURLOverride string) (string, string, map[string]string) {
	merged := make(map[string]string)
	for k, v := range project.Variables {
		merged[k] = v
	}

	selectedEnvID := project.ActiveEnvID
	if cleanEnv := models.SlugifyName(envOverride); cleanEnv != "" {
		selectedEnvID = cleanEnv
	}

	var matchedEnv *models.ProjectEnvironment
	for i := range project.Environments {
		if project.Environments[i].ID == selectedEnvID {
			matchedEnv = &project.Environments[i]
			break
		}
	}
	if matchedEnv == nil && len(project.Environments) > 0 {
		matchedEnv = &project.Environments[0]
		selectedEnvID = matchedEnv.ID
	}

	baseURL := ""
	if matchedEnv != nil {
		baseURL = matchedEnv.BaseURL
		for k, v := range matchedEnv.Variables {
			merged[k] = v
		}
	}
	if strings.TrimSpace(project.CustomBaseURL) != "" && strings.TrimSpace(envOverride) == "" {
		baseURL = strings.TrimSpace(project.CustomBaseURL)
	}
	if strings.TrimSpace(baseURLOverride) != "" {
		baseURL = strings.TrimSpace(baseURLOverride)
	}

	merged["baseUrl"] = strings.TrimRight(baseURL, "/")
	return selectedEnvID, baseURL, merged
}

// ListHistory returns execution history records for the active project (optionally filtered by apiID).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ListHistory(projectID, apiID string, limit int) ([]models.ExecutionRecord, error) {
	return s.apiRepo.ListExecutionHistory(models.SlugifyName(projectID), models.SlugifyName(apiID), limit)
}

// DeleteHistory clears a single execution record or all history for a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) DeleteHistory(projectID, recordID string) error {
	return s.apiRepo.DeleteExecutionHistory(models.SlugifyName(projectID), recordID)
}

// DeleteHistoryByScope clears execution history scoped strictly to one API or one Variant without affecting other variants.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) DeleteHistoryByScope(projectID, apiID, variantID string) error {
	cleanProj := models.SlugifyName(projectID)
	cleanAPI := models.SlugifyName(apiID)
	cleanVar := strings.TrimSpace(variantID)
	if cleanVar != "" && cleanVar != "__general__" {
		cleanVar = models.SlugifyName(cleanVar)
	}
	return s.apiRepo.DeleteExecutionHistoryByScope(cleanProj, cleanAPI, cleanVar)
}

// ExportAPIJSON serializes a single API definition as a portable lpost.api v1 JSON bundle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ExportAPIJSON(projectID, apiID string, scrubSecrets bool) (string, error) {
	api, err := s.GetAPI(projectID, apiID)
	if err != nil {
		return "", err
	}
	exported := *api
	if scrubSecrets {
		exported.Auth.Token = ""
		exported.Auth.Password = ""
		exported.Auth.JWTSecret = ""
		exported.Auth.OAuth2ClientSecret = ""
		exported.Auth.OAuth2Password = ""
		exported.Auth.OAuth2RefreshToken = ""
		exported.Auth.APIKeyValue = ""
	}
	bundle := models.APIExportBundle{
		Kind:          models.KindAPI,
		SchemaVersion: models.SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		API:           exported,
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ImportAPIJSON validates an lpost.api v1 JSON bundle and applies name-based upsert or copy import into projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ImportAPIJSON(projectID, rawJSON string, mode models.ImportMode) (*models.APIImportResult, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	if mode == "" {
		mode = models.ImportModeUpsert
	}

	var bundle models.APIExportBundle
	if err := json.Unmarshal([]byte(rawJSON), &bundle); err != nil {
		return nil, fmt.Errorf("parse lpost.api json: %w", err)
	}
	if bundle.Kind != models.KindAPI {
		return nil, fmt.Errorf("unsupported bundle kind %q: expected %q", bundle.Kind, models.KindAPI)
	}
	if bundle.SchemaVersion != models.SchemaVersion {
		return nil, fmt.Errorf("unsupported schemaVersion %d", bundle.SchemaVersion)
	}

	apiName := strings.TrimSpace(bundle.API.Name)
	if apiName == "" {
		apiName = strings.TrimSpace(bundle.API.ID)
	}
	apiID := models.SlugifyName(apiName)
	if apiID == "" {
		return nil, errors.New("imported api must have a valid name or id")
	}

	exists, err := s.apiRepo.APIExists(projID, apiID)
	if err != nil {
		return nil, err
	}

	action := "created"
	if exists {
		if mode == models.ImportModeCopy {
			apiID, apiName, err = s.allocateCopyAPIName(projID, apiID, apiName)
			if err != nil {
				return nil, err
			}
			action = "copied"
		} else {
			action = "updated"
		}
	}

	target := bundle.API
	target.ProjectID = projID
	target.ID = apiID
	target.Name = apiName
	if target.Method == "" {
		target.Method = http.MethodGet
	}
	if action != "updated" {
		target.SortOrder, _ = s.apiRepo.NextAPISortOrder(projID)
	}

	if err := s.apiRepo.UpsertAPI(&target); err != nil {
		return nil, err
	}
	saved, err := s.apiRepo.GetAPI(projID, apiID)
	if err != nil {
		return nil, err
	}
	return &models.APIImportResult{
		Action: action,
		APIID:  saved.ID,
		API:    *saved,
	}, nil
}

// ExportSchemaJSON exports an API's JSON Form Schema as a standalone lpost.schema v1 artifact.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ExportSchemaJSON(projectID, apiID string) (string, error) {
	api, err := s.GetAPI(projectID, apiID)
	if err != nil {
		return "", err
	}
	bundle := models.SchemaExportBundle{
		Kind:          models.KindSchema,
		SchemaVersion: models.SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		Name:          api.Name,
		Schema:        api.Schema,
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ExportRunJSON serializes an execution history record as a shareable lpost.run v1 snapshot.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ExportRunJSON(recordID string) (string, error) {
	rec, err := s.apiRepo.GetExecutionRecord(recordID)
	if err != nil {
		return "", err
	}
	bundle := models.RunExportBundle{
		Kind:          models.KindRun,
		SchemaVersion: models.SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		Run:           *rec,
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ImportPostmanCollection converts a Postman Collection v2.1 JSON into name-keyed LPost APIs inside targetProjectID (or a new project named after the collection).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ImportPostmanCollection(targetProjectID, rawJSON string) (*models.PostmanImportResult, error) {
	var col postmanCollection
	if err := json.Unmarshal([]byte(rawJSON), &col); err != nil {
		return nil, fmt.Errorf("parse postman collection json: %w", err)
	}
	if len(col.Item) == 0 {
		return nil, errors.New("postman collection contains no items")
	}

	projID := models.SlugifyName(targetProjectID)
	projName := strings.TrimSpace(col.Info.Name)
	if projName == "" {
		projName = "Postman Import"
	}

	if projID == "" {
		projID = models.SlugifyName(projName)
		exists, err := s.projectRepo.ProjectExists(projID)
		if err != nil {
			return nil, err
		}
		if !exists {
			if _, err := s.projectSvc.CreateProject(projName, col.Info.Description, ""); err != nil {
				return nil, err
			}
		}
	} else {
		proj, err := s.projectRepo.GetProjectByID(projID)
		if err != nil {
			return nil, err
		}
		projName = proj.Name
	}

	importedIDs := make([]string, 0)
	sortIdx, _ := s.apiRepo.NextAPISortOrder(projID)

	var walk func(items []postmanItem, folder string) error
	walk = func(items []postmanItem, folder string) error {
		for _, item := range items {
			if len(item.Item) > 0 {
				subFolder := item.Name
				if folder != "" {
					subFolder = folder + "/" + item.Name
				}
				if err := walk(item.Item, subFolder); err != nil {
					return err
				}
				continue
			}
			if item.Request == nil {
				continue
			}
			apiName := strings.TrimSpace(item.Name)
			if apiName == "" {
				apiName = "Request"
			}
			apiID := models.SlugifyName(apiName)
			if apiID == "" {
				continue
			}

			pathStr, qParams := parsePostmanURL(item.Request.URL)
			headers := make([]models.KeyValueItem, 0, len(item.Request.Header))
			for _, h := range item.Request.Header {
				if strings.TrimSpace(h.Key) == "" {
					continue
				}
				headers = append(headers, models.KeyValueItem{
					Key:     h.Key,
					Value:   h.Value,
					Enabled: !h.Disabled,
				})
			}

			rawBody := ""
			if item.Request.Body != nil && item.Request.Body.Mode == "raw" {
				rawBody = item.Request.Body.Raw
			}
			// Preserve Postman's implicit Content-Type: application/json for raw JSON requests.
			trimmedImportBody := strings.TrimSpace(rawBody)
			if trimmedImportBody != "" && (strings.HasPrefix(trimmedImportBody, "{") || strings.HasPrefix(trimmedImportBody, "[")) {
				hasCT := false
				for _, h := range headers {
					if strings.EqualFold(strings.TrimSpace(h.Key), "Content-Type") {
						hasCT = true
						break
					}
				}
				if !hasCT {
					headers = append(headers, models.KeyValueItem{
						Key:     "Content-Type",
						Value:   "application/json",
						Enabled: true,
					})
				}
			}

			authCfg := parsePostmanAuth(item.Request.Auth)
			api := &models.APIDefinition{
				ID:          apiID,
				ProjectID:   projID,
				Folder:      folder,
				Name:        apiName,
				Method:      strings.ToUpper(strings.TrimSpace(item.Request.Method)),
				Path:        pathStr,
				QueryParams: qParams,
				Headers:     headers,
				RawBody:     rawBody,
				Schema:      InferSchemaFromJSON(rawBody),
				Auth:        authCfg,
				Assertions:  []models.AssertionRule{{ID: "status-2xx", Type: "status", Expected: "2xx", Enabled: true}},
				SortOrder:   sortIdx,
			}
			sortIdx++
			if err := s.apiRepo.UpsertAPI(api); err != nil {
				return err
			}
			importedIDs = append(importedIDs, apiID)
		}
		return nil
	}

	if err := walk(col.Item, ""); err != nil {
		return nil, err
	}

	return &models.PostmanImportResult{
		ProjectID:    projID,
		ProjectName:  projName,
		ImportedAPIs: len(importedIDs),
		APIIDs:       importedIDs,
	}, nil
}

// InferSchemaFromJSON inspects a JSON object string and builds initial SchemaFieldDef entries for Form View.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func InferSchemaFromJSON(rawJSON string) []models.SchemaFieldDef {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return []models.SchemaFieldDef{}
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return []models.SchemaFieldDef{}
	}

	fields := make([]models.SchemaFieldDef, 0)
	var flatten func(prefix string, m map[string]any)
	flatten = func(prefix string, m map[string]any) {
		for k, v := range m {
			fullPath := k
			if prefix != "" {
				fullPath = prefix + "." + k
			}
			switch typed := v.(type) {
			case map[string]any:
				if len(typed) == 0 {
					fields = append(fields, models.SchemaFieldDef{Path: fullPath, Type: "object", Label: k, DefaultValue: "{}"})
				} else {
					flatten(fullPath, typed)
				}
			case []any:
				rawArr, _ := json.Marshal(typed)
				fields = append(fields, models.SchemaFieldDef{Path: fullPath, Type: "array", Label: k, DefaultValue: string(rawArr)})
			case bool:
				fields = append(fields, models.SchemaFieldDef{Path: fullPath, Type: "boolean", Label: k, DefaultValue: fmt.Sprintf("%v", typed)})
			case float64:
				fields = append(fields, models.SchemaFieldDef{Path: fullPath, Type: "number", Label: k, DefaultValue: stringifyJSONValue(typed)})
			default:
				fields = append(fields, models.SchemaFieldDef{Path: fullPath, Type: "string", Label: k, DefaultValue: stringifyJSONValue(typed)})
			}
		}
	}
	flatten("", obj)
	return fields
}

// allocateCopyAPIName finds an unused -copy suffixed API name-ID inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) allocateCopyAPIName(projectID, baseID, baseName string) (string, string, error) {
	candID := baseID + "-copy"
	candName := baseName + " Copy"
	for i := 2; ; i++ {
		exists, err := s.apiRepo.APIExists(projectID, candID)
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

// redactHeaderMap masks Authorization and sensitive API key headers before persisting history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func redactHeaderMap(in map[string]string) map[string]string {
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

// wireSafeHeaderMap keeps all non-secret headers verbatim and summarizes secret headers (scheme + byte length) for live HTTP diagnostics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func wireSafeHeaderMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		if !isSensitiveKey(strings.ToLower(k)) {
			out[k] = v
			continue
		}
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			out[k] = "[EMPTY]"
			continue
		}
		if idx := strings.IndexByte(trimmed, ' '); idx > 0 && idx < 16 {
			scheme := trimmed[:idx]
			secret := strings.TrimSpace(trimmed[idx+1:])
			preview := secret
			if len(preview) > 6 {
				preview = preview[:6] + "…"
			}
			out[k] = fmt.Sprintf("%s %s [len=%d]", scheme, preview, len(secret))
		} else {
			preview := trimmed
			if len(preview) > 6 {
				preview = preview[:6] + "…"
			}
			out[k] = fmt.Sprintf("%s [len=%d]", preview, len(trimmed))
		}
	}
	return out
}

// hasHeaderFold checks whether headers already contains name ignoring ASCII case.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func hasHeaderFold(headers map[string]string, name string) bool {
	for k := range headers {
		if strings.EqualFold(k, name) {
			return true
		}
	}
	return false
}

// getHeaderFold fetches a header value ignoring ASCII case.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func getHeaderFold(headers map[string]string, name string) string {
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

// setHeaderFold replaces any existing case-insensitive match for name before assigning val.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func setHeaderFold(headers map[string]string, name, val string) {
	for k := range headers {
		if strings.EqualFold(k, name) {
			delete(headers, k)
		}
	}
	headers[name] = val
}

// collectUnresolvedVars detects any leftover {{variable}} tokens in URL, headers, or body for live HTTP diagnostics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func collectUnresolvedVars(targetURL string, headers map[string]string, body string) []string {
	seen := make(map[string]struct{})
	scan := func(s string) {
		for _, m := range unresolvedVarRegex.FindAllString(s, -1) {
			seen[m] = struct{}{}
		}
	}
	scan(targetURL)
	for k, v := range headers {
		scan(k)
		scan(v)
	}
	scan(body)
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for v := range seen {
		out = append(out, v)
	}
	return out
}

// buildWireLog constructs a live HTTPWireLog snapshot for the bottom debug console from an ExecutionRecord.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func buildWireLog(
	rec *models.ExecutionRecord,
	authType string,
	rawReqHeaders map[string]string,
	rawReqBody string,
	warnings []string,
) models.HTTPWireLog {
	if rec == nil {
		return models.HTTPWireLog{}
	}
	failed := make([]string, 0)
	for _, a := range rec.Assertions {
		if !a.Passed {
			failed = append(failed, a.Message)
		}
	}
	if authType == "" {
		authType = "none"
	}
	diags := append([]string{}, warnings...)
	if hint := diagnoseHTTPFailure(rec.StatusCode, rec.Error, authType, rawReqHeaders); hint != "" {
		diags = append(diags, hint)
	}
	return models.HTTPWireLog{
		ID:              rec.ID,
		Timestamp:       rec.ExecutedAt,
		ProjectID:       rec.ProjectID,
		APIID:           rec.APIID,
		APIName:         rec.APIName,
		Method:          rec.Method,
		ResolvedURL:     rec.ResolvedURL,
		AuthType:        authType,
		RequestHeaders:  wireSafeHeaderMap(rawReqHeaders),
		RequestBody:     rawReqBody,
		RequestBytes:    len([]byte(rawReqBody)),
		StatusCode:      rec.StatusCode,
		StatusText:      rec.StatusText,
		LatencyMs:       rec.LatencyMs,
		ResponseHeaders: rec.ResponseHeaders,
		ResponseBody:    rec.ResponseBody,
		ResponseBytes:   int(rec.ResponseSize),
		AssertionsPass:  rec.AssertionsPass,
		FailedAsserts:   failed,
		Error:           rec.Error,
		Warnings:        diags,
	}
}

// diagnoseHTTPFailure produces an actionable troubleshooting hint for network/TLS/auth/4xx/5xx API failures.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func diagnoseHTTPFailure(statusCode int, errMsg, authType string, reqHeaders map[string]string) string {
	lowerErr := strings.ToLower(errMsg)
	if errMsg != "" {
		switch {
		case strings.Contains(lowerErr, "x509") || strings.Contains(lowerErr, "certificate"):
			return "Diagnóstico: Error de certificado TLS/SSL en el servidor destino. Verifica si el dominio usa certificado autofirmado o VPN."
		case strings.Contains(lowerErr, "no such host") || strings.Contains(lowerErr, "lookup"):
			return "Diagnóstico: No se pudo resolver el dominio (DNS). Revisa la URL Base, VPN o conexión a internet."
		case strings.Contains(lowerErr, "timeout") || strings.Contains(lowerErr, "deadline exceeded"):
			return "Diagnóstico: Tiempo de espera agotado (30s). El servidor no respondió a tiempo o el puerto está bloqueado."
		case strings.Contains(lowerErr, "connection refused"):
			return "Diagnóstico: Conexión rechazada. Verifica que el servicio esté encendido en ese host/puerto."
		default:
			return "Diagnóstico: Fallo de transporte/autenticación antes de recibir respuesta HTTP. Revisa el detalle de error y headers enviados abajo."
		}
	}
	switch {
	case statusCode == 401 || statusCode == 403:
		return fmt.Sprintf("Diagnóstico (HTTP %d): Credenciales rechazadas o faltantes (Auth activo: %s). Revisa Authorization en HEADERS ENVIADOS y la configuración de Auth Global / API.", statusCode, authType)
	case statusCode == 415:
		return fmt.Sprintf("Diagnóstico (HTTP 415): El servidor rechazó el Content-Type (%q). Compáralo contra Postman.", getHeaderFold(reqHeaders, "Content-Type"))
	case statusCode == 400 || statusCode == 417 || statusCode == 422:
		return fmt.Sprintf("Diagnóstico (HTTP %d): El servidor recibió la petición pero rechazó el formato/datos del body o algún header requerido. Usa 'COPIAR cURL' y compáralo campo por campo con Postman.", statusCode)
	case statusCode == 404:
		return "Diagnóstico (HTTP 404): Ruta no encontrada. Revisa la URL resuelta (Base URL + Path + método HTTP)."
	case statusCode >= 500:
		return fmt.Sprintf("Diagnóstico (HTTP %d): Error interno del servidor remoto. Revisa el body de respuesta y los datos enviados.", statusCode)
	default:
		return ""
	}
}

// Postman Collection v2.1 minimal subset structs for best-effort import.
type postmanCollection struct {
	Info struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"info"`
	Item []postmanItem `json:"item"`
}

type postmanItem struct {
	Name    string          `json:"name"`
	Item    []postmanItem   `json:"item"`
	Request *postmanRequest `json:"request"`
}

type postmanRequest struct {
	Method string          `json:"method"`
	Header []postmanKV     `json:"header"`
	URL    json.RawMessage `json:"url"`
	Body   *struct {
		Mode string `json:"mode"`
		Raw  string `json:"raw"`
	} `json:"body"`
	Auth *postmanAuth `json:"auth"`
}

type postmanKV struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled"`
}

type postmanAuth struct {
	Type   string      `json:"type"`
	Bearer []postmanKV `json:"bearer"`
	Basic  []postmanKV `json:"basic"`
	APIKey []postmanKV `json:"apikey"`
}

// parsePostmanURL converts Postman raw/object URLs into relative {{baseUrl}}-friendly paths and query items.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func parsePostmanURL(raw json.RawMessage) (string, []models.KeyValueItem) {
	if len(raw) == 0 {
		return "/", []models.KeyValueItem{}
	}
	var asStr string
	if err := json.Unmarshal(raw, &asStr); err == nil {
		return normalizePostmanRawURL(asStr), []models.KeyValueItem{}
	}

	var obj struct {
		Raw   string      `json:"raw"`
		Path  []string    `json:"path"`
		Query []postmanKV `json:"query"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return "/", []models.KeyValueItem{}
	}

	qItems := make([]models.KeyValueItem, 0, len(obj.Query))
	for _, q := range obj.Query {
		if strings.TrimSpace(q.Key) == "" {
			continue
		}
		qItems = append(qItems, models.KeyValueItem{
			Key:     q.Key,
			Value:   q.Value,
			Enabled: !q.Disabled,
		})
	}

	if len(obj.Path) > 0 {
		return "/" + strings.Join(obj.Path, "/"), qItems
	}
	return normalizePostmanRawURL(obj.Raw), qItems
}

// normalizePostmanRawURL strips query string and preserves relative paths or full URLs cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func normalizePostmanRawURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if idx := strings.Index(trimmed, "?"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if trimmed == "" {
		return "/"
	}
	return trimmed
}

// parsePostmanAuth translates Postman bearer/basic/apikey auth blocks into LPost AuthConfig.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func parsePostmanAuth(a *postmanAuth) models.AuthConfig {
	if a == nil {
		return models.AuthConfig{Type: "none"}
	}
	lookup := func(items []postmanKV, key string) string {
		for _, it := range items {
			if it.Key == key {
				return it.Value
			}
		}
		return ""
	}
	switch strings.ToLower(a.Type) {
	case "bearer":
		return models.AuthConfig{Type: "bearer", Token: lookup(a.Bearer, "token")}
	case "basic":
		return models.AuthConfig{Type: "basic", Username: lookup(a.Basic, "username"), Password: lookup(a.Basic, "password")}
	case "apikey":
		loc := lookup(a.APIKey, "in")
		if loc == "" {
			loc = "header"
		}
		return models.AuthConfig{
			Type:           "apikey",
			APIKeyName:     lookup(a.APIKey, "key"),
			APIKeyValue:    lookup(a.APIKey, "value"),
			APIKeyLocation: loc,
		}
	default:
		return models.AuthConfig{Type: "none"}
	}
}
