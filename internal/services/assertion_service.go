// Package services implements JSONPath lookup and expected response assertion evaluation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"lpost/internal/models"
)

// EvaluateAssertions runs all enabled assertion rules against an HTTP status code and response body.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func EvaluateAssertions(rules []models.AssertionRule, statusCode int, responseBody string) ([]models.AssertionResult, bool) {
	results := make([]models.AssertionResult, 0, len(rules))
	allPass := true

	var parsedBody any
	hasJSON := false
	if strings.TrimSpace(responseBody) != "" {
		if err := json.Unmarshal([]byte(responseBody), &parsedBody); err == nil {
			hasJSON = true
		}
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		res := evaluateSingleRule(rule, statusCode, hasJSON, parsedBody)
		if !res.Passed {
			allPass = false
		}
		results = append(results, res)
	}

	return results, allPass
}

// evaluateSingleRule checks one assertion rule and builds a human-readable result record.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func evaluateSingleRule(rule models.AssertionRule, statusCode int, hasJSON bool, parsedBody any) models.AssertionResult {
	res := models.AssertionResult{
		RuleID:   rule.ID,
		Type:     rule.Type,
		Path:     rule.Path,
		Expected: rule.Expected,
	}

	switch strings.ToLower(strings.TrimSpace(rule.Type)) {
	case "status":
		res.Actual = strconv.Itoa(statusCode)
		exp := strings.TrimSpace(strings.ToLower(rule.Expected))
		if strings.HasSuffix(exp, "xx") && len(exp) == 3 {
			prefix := exp[:1]
			res.Passed = strings.HasPrefix(res.Actual, prefix)
		} else {
			res.Passed = res.Actual == strings.TrimSpace(rule.Expected)
		}
		if res.Passed {
			res.Message = fmt.Sprintf("HTTP status %s matched %s", res.Actual, rule.Expected)
		} else {
			res.Message = fmt.Sprintf("Expected HTTP status %s, got %s", rule.Expected, res.Actual)
		}
		return res

	case "json_exists", "json_not_empty", "json_equals", "json_contains":
		if !hasJSON {
			res.Passed = false
			res.Message = "Response body is not valid JSON"
			return res
		}
		val, found := LookupJSONPath(parsedBody, rule.Path)
		if !found {
			res.Passed = false
			res.Message = fmt.Sprintf("JSON path %q not found", rule.Path)
			return res
		}
		actualStr := stringifyJSONValue(val)
		res.Actual = actualStr

		switch strings.ToLower(strings.TrimSpace(rule.Type)) {
		case "json_exists":
			res.Passed = true
			res.Message = fmt.Sprintf("JSON path %q exists", rule.Path)
		case "json_not_empty":
			res.Passed = val != nil && strings.TrimSpace(actualStr) != "" && actualStr != "[]" && actualStr != "{}"
			if res.Passed {
				res.Message = fmt.Sprintf("JSON path %q is non-empty", rule.Path)
			} else {
				res.Message = fmt.Sprintf("JSON path %q is empty", rule.Path)
			}
		case "json_equals":
			res.Passed = actualStr == rule.Expected
			if res.Passed {
				res.Message = fmt.Sprintf("JSON path %q equals %q", rule.Path, rule.Expected)
			} else {
				res.Message = fmt.Sprintf("Expected %q at %q, got %q", rule.Expected, rule.Path, actualStr)
			}
		case "json_contains":
			res.Passed = strings.Contains(actualStr, rule.Expected)
			if res.Passed {
				res.Message = fmt.Sprintf("JSON path %q contains %q", rule.Path, rule.Expected)
			} else {
				res.Message = fmt.Sprintf("Expected %q to contain %q, got %q", rule.Path, rule.Expected, actualStr)
			}
		}
		return res

	default:
		res.Passed = false
		res.Message = fmt.Sprintf("Unsupported assertion type %q", rule.Type)
		return res
	}
}

// ExtractJSONPathString extracts a scalar string value from raw JSON using dot/index paths such as $.data.token.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func ExtractJSONPathString(rawJSON, path string) (string, bool) {
	var parsed any
	if err := json.Unmarshal([]byte(rawJSON), &parsed); err != nil {
		return "", false
	}
	val, ok := LookupJSONPath(parsed, path)
	if !ok || val == nil {
		return "", false
	}
	return stringifyJSONValue(val), true
}

// LookupJSONPath resolves simple dot and array-index JSONPath expressions (e.g. $.items[0].id or data.cianctel).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func LookupJSONPath(root any, path string) (any, bool) {
	cleaned := strings.TrimSpace(path)
	cleaned = strings.TrimPrefix(cleaned, "$")
	cleaned = strings.TrimPrefix(cleaned, ".")
	if cleaned == "" {
		return root, true
	}

	segments := splitPathSegments(cleaned)
	curr := root
	for _, seg := range segments {
		if curr == nil {
			return nil, false
		}
		if strings.HasPrefix(seg, "[") && strings.HasSuffix(seg, "]") {
			idxStr := seg[1 : len(seg)-1]
			idx, err := strconv.Atoi(idxStr)
			if err != nil {
				return nil, false
			}
			arr, ok := curr.([]any)
			if !ok || idx < 0 || idx >= len(arr) {
				return nil, false
			}
			curr = arr[idx]
			continue
		}

		obj, ok := curr.(map[string]any)
		if !ok {
			return nil, false
		}
		next, exists := obj[seg]
		if !exists {
			return nil, false
		}
		curr = next
	}
	return curr, true
}

// splitPathSegments tokenizes dot paths with optional bracket indices (e.g. "data.items[0].name").
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func splitPathSegments(path string) []string {
	parts := strings.Split(path, ".")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		for {
			openIdx := strings.Index(p, "[")
			if openIdx < 0 {
				if p != "" {
					out = append(out, p)
				}
				break
			}
			if openIdx > 0 {
				out = append(out, p[:openIdx])
			}
			closeIdx := strings.Index(p[openIdx:], "]")
			if closeIdx < 0 {
				out = append(out, p[openIdx:])
				break
			}
			end := openIdx + closeIdx + 1
			out = append(out, p[openIdx:end])
			p = p[end:]
			if p == "" {
				break
			}
		}
	}
	return out
}

// stringifyJSONValue converts a decoded JSON primitive or composite into a deterministic comparison string.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func stringifyJSONValue(v any) string {
	switch val := v.(type) {
	case nil:
		return "null"
	case string:
		return val
	case bool:
		return strconv.FormatBool(val)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	default:
		raw, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprintf("%v", val)
		}
		return string(raw)
	}
}
