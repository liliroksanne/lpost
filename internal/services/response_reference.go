package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"lpost/internal/models"
)

var responseReference = regexp.MustCompile(`\{\{response:(_self|[a-z0-9-]+):([^{}]*)\}\}`)

// resolveResponseReferences builds the request values from the latest source responses.
// It works on a copy so saved templates retain their reference expressions.
func (s *APIService) resolveResponseReferences(api *models.APIDefinition, envID, baseURL string, flowResponses map[string]string) (*models.APIDefinition, error) {
	request := *api
	request.Headers = slices.Clone(api.Headers)
	request.QueryParams = slices.Clone(api.QueryParams)
	sources := make(map[string]any)
	values := make(map[string]any)
	var resolveErr error

	resolve := func(reference string) any {
		if resolveErr != nil {
			return nil
		}
		if value, ok := values[reference]; ok {
			return value
		}
		match := responseReference.FindStringSubmatch(reference)
		source := match[1]
		if source == "_self" {
			source = api.ID
		}
		pointer, err := url.PathUnescape(match[2])
		if err != nil {
			resolveErr = fmt.Errorf("invalid response reference for API %q: %w", source, err)
			return nil
		}
		data, loaded := sources[source]
		if !loaded {
			body, fromFlow := flowResponses[source]
			if !fromFlow {
				body, err = s.apiRepo.LatestResponseBody(api.ProjectID, source, envID, baseURL)
				if err != nil {
					resolveErr = fmt.Errorf("response reference: run source API %q in this environment first: %w", source, err)
					return nil
				}
			}
			if !json.Valid([]byte(body)) {
				resolveErr = fmt.Errorf("response reference: latest response from API %q is not JSON", source)
				return nil
			}
			decoder := json.NewDecoder(strings.NewReader(body))
			decoder.UseNumber()
			if err := decoder.Decode(&data); err != nil {
				resolveErr = fmt.Errorf("decode source API %q: %w", source, err)
				return nil
			}
			sources[source] = data
		}
		value, found := lookupResponsePointer(data, pointer)
		if !found {
			resolveErr = fmt.Errorf("response reference: %q is missing from the latest response of API %q", pointer, source)
			return nil
		}
		values[reference] = value
		return value
	}

	replaceText := func(text string) string {
		return responseReference.ReplaceAllStringFunc(text, func(ref string) string {
			return stringifyJSONValue(resolve(ref))
		})
	}
	request.Path = responseReference.ReplaceAllStringFunc(api.Path, func(ref string) string {
		return url.PathEscape(stringifyJSONValue(resolve(ref)))
	})
	for _, items := range [][]models.KeyValueItem{request.Headers, request.QueryParams} {
		for i := range items {
			if items[i].Enabled && strings.TrimSpace(items[i].Key) != "" {
				items[i].Value = replaceText(items[i].Value)
			}
		}
	}
	if method := strings.ToUpper(strings.TrimSpace(api.Method)); method != "GET" && method != "HEAD" && method != "" {
		body := strings.TrimSpace(strings.TrimPrefix(api.RawBody, "\uFEFF"))
		if strings.HasPrefix(body, "{") || strings.HasPrefix(body, "[") {
			request.RawBody = replaceResponseJSON(api.RawBody, func(ref string, _ bool) any { return resolve(ref) })
		} else {
			request.RawBody = replaceText(api.RawBody)
		}
	}

	request.Auth.Token = replaceText(api.Auth.Token)
	request.Auth.APIKeyValue = replaceText(api.Auth.APIKeyValue)
	return &request, resolveErr
}

// PreviewResponseBody resolves a draft using the local execution history.
func (s *APIService) PreviewResponseBody(project *models.Project, apiID, rawBody string) (string, error) {
	envID, baseURL, vars := s.resolveRuntimeEnv(project, "", "")
	api := &models.APIDefinition{ProjectID: project.ID, ID: apiID, Method: "POST", RawBody: rawBody}
	resolved, err := s.resolveResponseReferences(api, envID, baseURL, nil)
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(InterpolateTemplate(resolved.RawBody, vars), "\uFEFF"), nil
}

func lookupResponsePointer(data any, pointer string) (any, bool) {
	if pointer == "" {
		return data, true
	}
	path, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return nil, false
	}
	unescape := strings.NewReplacer("~1", "/", "~0", "~")
	for _, segment := range strings.Split(path, "/") {
		switch node := data.(type) {
		case map[string]any:
			data, ok = node[unescape.Replace(segment)]
			if !ok {
				return nil, false
			}
		case []any:
			i, err := strconv.Atoi(segment)
			if err != nil || i < 0 || i >= len(node) || strconv.Itoa(i) != segment {
				return nil, false
			}
			data = node[i]
		default:
			return nil, false
		}
	}
	return data, true
}

// Inside JSON strings, escape content; outside strings, insert a typed JSON value.
func replaceResponseJSON(body string, resolve func(string, bool) any) string {
	var out bytes.Buffer
	cursor := 0
	quoted, escaped := false, false
	for _, match := range responseReference.FindAllStringIndex(body, -1) {
		prefix := body[cursor:match[0]]
		out.WriteString(prefix)
		for _, ch := range prefix {
			switch {
			case escaped:
				escaped = false
			case quoted && ch == '\\':
				escaped = true
			case ch == '"':
				quoted = !quoted
			}
		}
		value := resolve(body[match[0]:match[1]], quoted)
		if quoted {
			encoded, _ := json.Marshal(stringifyJSONValue(value))
			out.Write(encoded[1 : len(encoded)-1])
		} else {
			encoded, _ := json.Marshal(value)
			out.Write(encoded)
		}
		escaped = false
		cursor = match[1]
	}
	out.WriteString(body[cursor:])
	return out.String()
}

func hasResponseReference(items []models.KeyValueItem) bool {
	for _, item := range items {
		if item.Enabled && responseReference.MatchString(item.Value) {
			return true
		}
	}
	return false
}
