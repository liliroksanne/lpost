// Package services implements dynamic JSON field generators (random numeric/alphanumeric, timestamp RRN, sequential, and enum).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"lpost/internal/models"
)

const (
	alphaNumChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	hexChars      = "0123456789ABCDEF"
)

var (
	androidModels = []string{
		"Android-GalaxyS24",
		"Android-Pixel9Pro",
		"Android-Xiaomi14",
		"Android-MotoEdge50",
		"Android-OnePlus12",
		"Android-RedmiNote13",
		"Android-OppoReno12",
		"Android-GalaxyA55",
	}
	iosModels = []string{
		"iOS-iPhone16Pro",
		"iOS-iPhone15",
		"iOS-iPhone14ProMax",
		"iOS-iPhone13",
		"iOS-iPadProM4",
		"iOS-iPadAir",
	}
	pcModels = []string{
		"PC-Windows11-DellXPS",
		"PC-Windows11-ThinkPadX1",
		"PC-Windows11-HPSpectre",
		"PC-Windows10-AsusZenBook",
		"PC-Linux-Ubuntu24",
		"PC-macOS-MacBookProM4",
	}
)

// GenerateAdvancedFieldValue produces a generated value according to SchemaFieldAdvanced rules and reports if seq state changed.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func GenerateAdvancedFieldValue(field *models.SchemaFieldDef) (string, bool) {
	if field == nil || field.Advanced == nil {
		return field.DefaultValue, false
	}
	adv := field.Advanced
	mode := strings.ToLower(strings.TrimSpace(adv.Mode))

	targetLen := adv.Length
	if targetLen <= 0 {
		targetLen = adv.MaxDigits
	}
	if targetLen <= 0 {
		targetLen = 12
	}
	if adv.MaxDigits > 0 && targetLen > adv.MaxDigits {
		targetLen = adv.MaxDigits
	}

	prefix := adv.Prefix
	bodyLen := targetLen - len(prefix)
	if bodyLen < 1 {
		bodyLen = 1
	}

	switch mode {
	case "random_numeric":
		return fitMaxLen(prefix+randomDigits(bodyLen), adv.MaxDigits), false

	case "random_alphanumeric":
		return fitMaxLen(prefix+randomAlphaNum(bodyLen), adv.MaxDigits), false

	case "timestamp_rrn":
		// ISO-8583 / RRN style: timestamp digits combined with a rolling sequence to prevent same-second collisions.
		nextSeq := adv.SeqCurrent + 1
		if nextSeq <= 0 {
			nextSeq = adv.SeqStart
			if nextSeq <= 0 {
				nextSeq = 1
			}
		}
		adv.SeqCurrent = nextSeq

		now := time.Now().UTC()
		// Build a 10-digit timestamp core (YDDDHHMMSS) plus rolling 2-digit sequence, then fit strictly to targetLen.
		yearDigit := now.Year() % 10
		julianDay := now.YearDay()
		tsCore := fmt.Sprintf("%d%03d%02d%02d%02d", yearDigit, julianDay, now.Hour(), now.Minute(), now.Second())
		seqPart := fmt.Sprintf("%02d", nextSeq%100)
		combined := tsCore + seqPart

		if bodyLen < len(combined) {
			// Keep the least-significant timestamp+sequence digits so uniqueness is preserved within maxDigits.
			combined = combined[len(combined)-bodyLen:]
		} else if bodyLen > len(combined) {
			combined = combined + randomDigits(bodyLen-len(combined))
		}
		return fitMaxLen(prefix+combined, adv.MaxDigits), true

	case "sequential":
		nextSeq := adv.SeqCurrent + 1
		if adv.SeqCurrent == 0 && adv.SeqStart > 0 {
			nextSeq = adv.SeqStart
		}
		if adv.MaxDigits > 0 && adv.MaxDigits <= 18 {
			limit := int64(math.Pow10(adv.MaxDigits))
			if nextSeq >= limit {
				nextSeq = 1
			}
		}
		adv.SeqCurrent = nextSeq
		formatted := fmt.Sprintf("%0*d", bodyLen, nextSeq)
		return fitMaxLen(prefix+formatted, adv.MaxDigits), true

	case "enum":
		if len(adv.EnumValues) > 0 {
			return adv.EnumValues[0], false
		}
		return field.DefaultValue, false

	case "device_model":
		model := pickDeviceModel(adv.DevicePlatform)
		if prefix != "" {
			model = prefix + model
		}
		return model, false

	case "device_serial":
		return generateDeviceSerial(adv, targetLen), false

	default:
		return field.DefaultValue, false
	}
}

// ApplyAdvancedFieldGenerators injects auto-generated values (random, RRN, sequential) into api.RawBody before execution.
// Returns true if any sequential counter mutated and should be persisted back to SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func ApplyAdvancedFieldGenerators(api *models.APIDefinition, forceAll bool) bool {
	if api == nil || len(api.Schema) == 0 {
		return false
	}

	updates := make(map[string]any)
	seqMutated := false

	for i := range api.Schema {
		field := &api.Schema[i]
		if field.Advanced == nil || strings.TrimSpace(field.Path) == "" {
			continue
		}
		mode := strings.ToLower(strings.TrimSpace(field.Advanced.Mode))
		if mode == "" || mode == "none" || mode == "enum" {
			continue
		}
		if !forceAll && !field.Advanced.AutoGenerate {
			continue
		}

		valStr, mutated := GenerateAdvancedFieldValue(field)
		if mutated {
			seqMutated = true
		}

		if field.Type == "number" {
			if num, err := strconv.ParseFloat(valStr, 64); err == nil {
				updates[field.Path] = num
				continue
			}
		}
		updates[field.Path] = valStr
	}

	if len(updates) == 0 {
		return seqMutated
	}

	obj := map[string]any{}
	if trimmed := strings.TrimSpace(api.RawBody); trimmed != "" {
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.UseNumber()
		if err := dec.Decode(&obj); err != nil {
			// Do not overwrite user RawBody when JSON temporarily contains syntax errors.
			return seqMutated
		}
	}
	for dotPath, val := range updates {
		setNestedJSONKey(obj, dotPath, val)
	}
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(obj); err == nil {
		api.RawBody = strings.TrimRight(buf.String(), "\n")
	}
	return seqMutated
}

// ApplyVariablePools injects active values from linked global or variant-local VariablePools into api.RawBody right before execution.
// Returns true if any JSON path was injected or updated.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func ApplyVariablePools(api *models.APIDefinition, pools []models.VariablePool) bool {
	if api == nil || len(api.Schema) == 0 || len(pools) == 0 {
		return false
	}

	poolByID := make(map[string]models.VariablePool, len(pools))
	for _, p := range pools {
		poolByID[strings.TrimSpace(p.ID)] = p
	}

	apiVariant := strings.TrimSpace(api.Variant)
	updates := make(map[string]any)

	for i := range api.Schema {
		field := &api.Schema[i]
		if field.Advanced == nil || strings.TrimSpace(field.Path) == "" {
			continue
		}
		if strings.ToLower(strings.TrimSpace(field.Advanced.Mode)) != "pool" {
			continue
		}
		poolID := strings.TrimSpace(field.Advanced.PoolID)
		pool, ok := poolByID[poolID]
		if !ok {
			continue
		}
		// Enforce variant scope coherence: variant-local pools apply only to APIs in that variant.
		if strings.ToLower(strings.TrimSpace(pool.Scope)) == "variant" && strings.TrimSpace(pool.VariantID) != "" {
			if apiVariant != strings.TrimSpace(pool.VariantID) {
				continue
			}
		}
		valStr := pool.ActiveValue
		if valStr == "" && len(pool.Values) > 0 {
			valStr = pool.Values[0]
		}
		updates[field.Path] = coercePoolFieldValue(field.Type, valStr)
	}

	if len(updates) == 0 {
		return false
	}

	obj := map[string]any{}
	if trimmed := strings.TrimSpace(api.RawBody); trimmed != "" {
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.UseNumber()
		if err := dec.Decode(&obj); err != nil {
			return false
		}
	}
	for dotPath, val := range updates {
		setNestedJSONKey(obj, dotPath, val)
	}
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(obj); err == nil {
		api.RawBody = strings.TrimRight(buf.String(), "\n")
		return true
	}
	return false
}

// coercePoolFieldValue converts a string pool value to number/boolean when the schema field requests it.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func coercePoolFieldValue(fieldType, raw string) any {
	switch strings.ToLower(strings.TrimSpace(fieldType)) {
	case "number":
		if num, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil {
			return num
		}
	case "boolean":
		low := strings.ToLower(strings.TrimSpace(raw))
		if low == "true" {
			return true
		}
		if low == "false" {
			return false
		}
	}
	return raw
}

// randomDigits generates n cryptographically random decimal digits.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func randomDigits(n int) string {
	var b strings.Builder
	b.Grow(n)
	ten := big.NewInt(10)
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, ten)
		if err != nil {
			b.WriteByte('0')
			continue
		}
		b.WriteByte(byte('0' + v.Int64()))
	}
	return b.String()
}

// randomAlphaNum generates n cryptographically random uppercase alphanumeric characters.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func randomAlphaNum(n int) string {
	var b strings.Builder
	b.Grow(n)
	maxVal := big.NewInt(int64(len(alphaNumChars)))
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, maxVal)
		if err != nil {
			b.WriteByte('A')
			continue
		}
		b.WriteByte(alphaNumChars[v.Int64()])
	}
	return b.String()
}

// fitMaxLen truncates s to maxLen characters when maxLen > 0.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func fitMaxLen(s string, maxLen int) string {
	if maxLen > 0 && len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}

// pickDeviceModel selects a realistic device model string for android, ios, pc, or any platform.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func pickDeviceModel(platform string) string {
	var pool []string
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "android":
		pool = androidModels
	case "ios":
		pool = iosModels
	case "pc":
		pool = pcModels
	default:
		pool = make([]string, 0, len(androidModels)+len(iosModels)+len(pcModels))
		pool = append(pool, androidModels...)
		pool = append(pool, iosModels...)
		pool = append(pool, pcModels...)
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
	if err != nil {
		return pool[0]
	}
	return pool[v.Int64()]
}

// generateDeviceSerial generates a device serial string with configurable length, charset, prefix, and optional hyphens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func generateDeviceSerial(adv *models.SchemaFieldAdvanced, targetLen int) string {
	if targetLen <= 0 {
		targetLen = 16
	}
	prefix := adv.Prefix
	bodyLen := targetLen - len(prefix)
	if bodyLen < 1 {
		bodyLen = 1
	}

	var rawBody string
	switch strings.ToLower(strings.TrimSpace(adv.Charset)) {
	case "numeric":
		rawBody = randomDigits(bodyLen)
	case "hex":
		rawBody = randomFromAlphabet(hexChars, bodyLen)
	default:
		rawBody = randomAlphaNum(bodyLen)
	}

	full := prefix + rawBody
	if adv.MaxDigits > 0 && len(full) > adv.MaxDigits {
		full = full[:adv.MaxDigits]
	}

	if !adv.IncludeHyphens {
		return full
	}

	group := adv.GroupSize
	if group <= 0 {
		group = 4
	}
	parts := make([]string, 0, (len(full)/group)+1)
	for i := 0; i < len(full); i += group {
		end := i + group
		if end > len(full) {
			end = len(full)
		}
		parts = append(parts, full[i:end])
	}
	return strings.Join(parts, "-")
}

// randomFromAlphabet generates n cryptographically random characters drawn from alphabet.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func randomFromAlphabet(alphabet string, n int) string {
	var b strings.Builder
	b.Grow(n)
	maxVal := big.NewInt(int64(len(alphabet)))
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, maxVal)
		if err != nil {
			b.WriteByte(alphabet[0])
			continue
		}
		b.WriteByte(alphabet[v.Int64()])
	}
	return b.String()
}
