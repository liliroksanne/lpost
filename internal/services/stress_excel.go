// Package services builds native Microsoft Excel (.xlsx) stress reports with styled tables and embedded OOXML charts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"math"
	"sort"
	"strings"

	"lpost/internal/models"
)

// computeStressGradeAndScore mirrors the frontend performance rubric (Excelente / Bueno / Malo / Pésimo).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func computeStressGradeAndScore(r *models.StressRunResult) (string, int) {
	if r == nil || r.Completed <= 0 {
		return "SIN DATOS", 0
	}
	errRate := float64(r.ErrorCount) / float64(r.Completed)
	score := 100.0
	score -= math.Min(65, errRate*180)
	if r.P95LatencyMs > 4000 {
		score -= 35
	} else if r.P95LatencyMs > 2000 {
		score -= 22
	} else if r.P95LatencyMs > 1000 {
		score -= 12
	} else if r.P95LatencyMs > 500 {
		score -= 5
	}
	if score < 0 {
		score = 0
	}
	finalScore := int(math.Round(score))
	switch {
	case finalScore >= 85 && errRate <= 0.01:
		return "EXCELENTE", finalScore
	case finalScore >= 65 && errRate <= 0.05:
		return "BUENO", finalScore
	case finalScore >= 40 && errRate <= 0.20:
		return "MALO", finalScore
	default:
		return "PÉSIMO", finalScore
	}
}

func xmlEsc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func xlColName(col int) string {
	name := ""
	for col > 0 {
		rem := (col - 1) % 26
		name = string(rune('A'+rem)) + name
		col = (col - 1) / 26
	}
	return name
}

func xlStrCell(col, row int, style int, val string) string {
	ref := fmt.Sprintf("%s%d", xlColName(col), row)
	return fmt.Sprintf(`<c r="%s" t="inlineStr" s="%d"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, xmlEsc(val))
}

func xlNumCell(col, row int, style int, val float64) string {
	ref := fmt.Sprintf("%s%d", xlColName(col), row)
	if math.IsNaN(val) || math.IsInf(val, 0) {
		val = 0
	}
	return fmt.Sprintf(`<c r="%s" s="%d"><v>%.4f</v></c>`, ref, style, val)
}

func xlIntCell(col, row int, style int, val int64) string {
	ref := fmt.Sprintf("%s%d", xlColName(col), row)
	return fmt.Sprintf(`<c r="%s" s="%d"><v>%d</v></c>`, ref, style, val)
}

// BuildStressExcelBytes constructs a genuine OpenXML .xlsx workbook with 3 sheets and 3 embedded native Excel charts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func BuildStressExcelBytes(report *models.StressRunResult, exchanges []models.StressExchange) ([]byte, error) {
	if report == nil {
		return nil, fmt.Errorf("stress report is required for Excel export")
	}

	grade, score := computeStressGradeAndScore(report)
	errRatePct := 0.0
	if report.Completed > 0 {
		errRatePct = (float64(report.ErrorCount) / float64(report.Completed)) * 100
	}

	// Prepare normalized timeline points (always at least 1 row so native Excel charts render cleanly).
	type timeRow struct {
		sec         float64
		sent        int64
		inFlight    int64
		intervalRPS float64
		p95         float64
		p99         float64
		cpu         float64
		ramMB       float64
	}
	timelineRows := make([]timeRow, 0, len(report.Timeline)+1)
	var prevCompleted int64
	var prevElapsed int64
	for _, tk := range report.Timeline {
		dtSec := float64(tk.ElapsedMs-prevElapsed) / 1000.0
		intervalRPS := tk.RPS
		if prevElapsed > 0 && dtSec > 0.05 {
			intervalRPS = float64(tk.Completed-prevCompleted) / dtSec
			if intervalRPS < 0 {
				intervalRPS = 0
			}
		}
		var cpu, ramMB float64
		if tk.Local != nil {
			if tk.Local.CPUPercent != nil {
				cpu = *tk.Local.CPUPercent
			}
			ramMB = float64(tk.Local.RAMUsedBytes) / (1024 * 1024)
		}
		timelineRows = append(timelineRows, timeRow{
			sec:         math.Round((float64(tk.ElapsedMs)/1000.0)*100) / 100,
			sent:        tk.Completed,
			inFlight:    tk.InFlight,
			intervalRPS: math.Round(intervalRPS*100) / 100,
			p95:         math.Round(tk.P95LatencyMs*100) / 100,
			p99:         math.Round(tk.P99LatencyMs*100) / 100,
			cpu:         math.Round(cpu*100) / 100,
			ramMB:       math.Round(ramMB*100) / 100,
		})
		prevCompleted = tk.Completed
		prevElapsed = tk.ElapsedMs
	}
	if len(timelineRows) == 0 {
		timelineRows = append(timelineRows, timeRow{
			sec:         math.Round((float64(report.ElapsedMs)/1000.0)*100) / 100,
			sent:        report.Completed,
			inFlight:    report.PeakInFlight,
			intervalRPS: math.Round(report.RPS*100) / 100,
			p95:         math.Round(report.P95LatencyMs*100) / 100,
			p99:         math.Round(report.P99LatencyMs*100) / 100,
		})
	}
	lastTimeRow := len(timelineRows) + 1

	// Build Sheet 1: Resumen Ejecutivo
	var s1 strings.Builder
	s1.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	s1.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	s1.WriteString(`<cols><col min="1" max="1" width="28" customWidth="1"/><col min="2" max="2" width="26" customWidth="1"/><col min="3" max="3" width="16" customWidth="1"/><col min="4" max="4" width="4" customWidth="1"/></cols>`)
	s1.WriteString(`<sheetData>`)

	rowNum := 1
	writeRow := func(sb *strings.Builder, cells ...string) {
		fmt.Fprintf(sb, `<row r="%d">`, rowNum)
		for _, c := range cells {
			sb.WriteString(c)
		}
		sb.WriteString(`</row>`)
		rowNum++
	}

	writeRow(&s1, xlStrCell(1, rowNum, 1, "LPOST // REPORTE DE PRUEBA DE ESTRÉS"), xlStrCell(2, rowNum, 1, report.ProfileName), xlStrCell(3, rowNum, 1, fmt.Sprintf("%s (%d/100)", grade, score)))
	writeRow(&s1, xlStrCell(1, rowNum, 2, "Métrica"), xlStrCell(2, rowNum, 2, "Valor"), xlStrCell(3, rowNum, 2, "Unidad / Nota"))

	kvRows := [][3]string{
		{"Perfil de Estrés", report.ProfileName, report.ProfileID},
		{"Flujo QA / Objetivo", report.TargetID, strings.ToUpper(report.TargetType)},
		{"URL Base", report.BaseURL, ""},
		{"Fecha de Ejecución", report.ExecutedAt, "UTC"},
		{"Calificación Rendimiento", grade, fmt.Sprintf("%d / 100", score)},
		{"Duración Total", fmt.Sprintf("%.2f", float64(report.ElapsedMs)/1000.0), "segundos"},
		{"Concurrencia Configurada", fmt.Sprintf("%d", report.Concurrency), "VUs"},
		{"Pico Concurrente Real", fmt.Sprintf("%d", report.PeakInFlight), "VUs activos"},
		{"Peticiones Enviadas", fmt.Sprintf("%d", report.Completed), "total"},
		{"Exitosas", fmt.Sprintf("%d", report.SuccessCount), "OK"},
		{"Errores", fmt.Sprintf("%d", report.ErrorCount), fmt.Sprintf("%.2f%% fallo", errRatePct)},
		{"Rendimiento Promedio (RPS)", fmt.Sprintf("%.2f", report.RPS), "req/s"},
		{"Latencia Mínima", fmt.Sprintf("%d", report.MinLatencyMs), "ms"},
		{"Latencia Promedio", fmt.Sprintf("%.2f", report.AvgLatencyMs), "ms"},
		{"Latencia P95", fmt.Sprintf("%.2f", report.P95LatencyMs), "ms"},
		{"Latencia P99", fmt.Sprintf("%.2f", report.P99LatencyMs), "ms"},
		{"Latencia Máxima", fmt.Sprintf("%d", report.MaxLatencyMs), "ms"},
	}
	for _, kv := range kvRows {
		writeRow(&s1, xlStrCell(1, rowNum, 3, kv[0]), xlStrCell(2, rowNum, 4, kv[1]), xlStrCell(3, rowNum, 4, kv[2]))
	}

	rowNum++
	writeRow(&s1, xlStrCell(1, rowNum, 2, "Código HTTP"), xlStrCell(2, rowNum, 2, "Cantidad"), xlStrCell(3, rowNum, 2, "Porcentaje"))
	statusKeys := make([]string, 0, len(report.StatusCounts))
	for k := range report.StatusCounts {
		statusKeys = append(statusKeys, k)
	}
	sort.Strings(statusKeys)
	for _, k := range statusKeys {
		cnt := report.StatusCounts[k]
		pct := 0.0
		if report.Completed > 0 {
			pct = (float64(cnt) / float64(report.Completed)) * 100
		}
		writeRow(&s1, xlStrCell(1, rowNum, 4, k), xlIntCell(2, rowNum, 4, int64(cnt)), xlStrCell(3, rowNum, 4, fmt.Sprintf("%.1f%%", pct)))
	}

	if len(report.ErrorBreakdown) > 0 {
		rowNum++
		writeRow(&s1, xlStrCell(1, rowNum, 2, "Detalle de Errores"), xlStrCell(2, rowNum, 2, "Ocurrencias"), xlStrCell(3, rowNum, 2, ""))
		errKeys := make([]string, 0, len(report.ErrorBreakdown))
		for k := range report.ErrorBreakdown {
			errKeys = append(errKeys, k)
		}
		sort.Strings(errKeys)
		for _, k := range errKeys {
			writeRow(&s1, xlStrCell(1, rowNum, 4, k), xlIntCell(2, rowNum, 4, int64(report.ErrorBreakdown[k])), xlStrCell(3, rowNum, 4, ""))
		}
	}

	s1.WriteString(`</sheetData><drawing r:id="rId1"/></worksheet>`)

	// Build Sheet 2: Serie Temporal
	var s2 strings.Builder
	s2.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	s2.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	s2.WriteString(`<cols><col min="1" max="8" width="17" customWidth="1"/></cols><sheetData>`)
	s2.WriteString(`<row r="1">`)
	headers2 := []string{"Tiempo (s)", "Enviadas", "VUs Activos", "RPS", "P95 (ms)", "P99 (ms)", "CPU Local (%)", "RAM Local (MB)"}
	for idx, h := range headers2 {
		s2.WriteString(xlStrCell(idx+1, 1, 2, h))
	}
	s2.WriteString(`</row>`)
	for i, tr := range timelineRows {
		r := i + 2
		fmt.Fprintf(&s2, `<row r="%d">`, r)
		s2.WriteString(xlNumCell(1, r, 4, tr.sec))
		s2.WriteString(xlIntCell(2, r, 4, tr.sent))
		s2.WriteString(xlIntCell(3, r, 4, tr.inFlight))
		s2.WriteString(xlNumCell(4, r, 4, tr.intervalRPS))
		s2.WriteString(xlNumCell(5, r, 4, tr.p95))
		s2.WriteString(xlNumCell(6, r, 4, tr.p99))
		s2.WriteString(xlNumCell(7, r, 4, tr.cpu))
		s2.WriteString(xlNumCell(8, r, 4, tr.ramMB))
		s2.WriteString(`</row>`)
	}
	s2.WriteString(`</sheetData><drawing r:id="rId1"/></worksheet>`)

	// Build Sheet 3: Peticiones (Sample Exchanges)
	var s3 strings.Builder
	s3.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	s3.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	s3.WriteString(`<cols><col min="1" max="2" width="11" customWidth="1"/><col min="3" max="3" width="10" customWidth="1"/><col min="4" max="4" width="44" customWidth="1"/><col min="5" max="6" width="14" customWidth="1"/><col min="7" max="7" width="48" customWidth="1"/></cols><sheetData>`)
	s3.WriteString(`<row r="1">`)
	headers3 := []string{"Iteración", "Paso", "Método", "URL", "HTTP Status", "Latencia (ms)", "Respuesta (muestra)"}
	for idx, h := range headers3 {
		s3.WriteString(xlStrCell(idx+1, 1, 2, h))
	}
	s3.WriteString(`</row>`)
	for i, ex := range exchanges {
		r := i + 2
		preview := ex.ResponsePreview
		if len(preview) > 220 {
			preview = preview[:220] + "..."
		}
		fmt.Fprintf(&s3, `<row r="%d">`, r)
		s3.WriteString(xlIntCell(1, r, 4, ex.Iteration))
		s3.WriteString(xlIntCell(2, r, 4, int64(ex.Step)))
		s3.WriteString(xlStrCell(3, r, 4, ex.Method))
		s3.WriteString(xlStrCell(4, r, 4, ex.URL))
		s3.WriteString(xlIntCell(5, r, 4, int64(ex.Status)))
		s3.WriteString(xlIntCell(6, r, 4, ex.LatencyMs))
		s3.WriteString(xlStrCell(7, r, 4, preview))
		s3.WriteString(`</row>`)
	}
	s3.WriteString(`</sheetData></worksheet>`)

	// Native DrawingML Line Charts referencing 'Serie Temporal'!
	chart1 := buildLineChartXML("Latencia P95 (ms) y RPS en el Tiempo", []chartSeriesSpec{
		{Name: "P95 (ms)", ColorHex: "E11D48", CatRange: fmt.Sprintf("'Serie Temporal'!$A$2:$A$%d", lastTimeRow), ValRange: fmt.Sprintf("'Serie Temporal'!$E$2:$E$%d", lastTimeRow)},
		{Name: "RPS", ColorHex: "2563EB", CatRange: fmt.Sprintf("'Serie Temporal'!$A$2:$A$%d", lastTimeRow), ValRange: fmt.Sprintf("'Serie Temporal'!$D$2:$D$%d", lastTimeRow)},
	})
	chart2 := buildLineChartXML("Recursos Locales: CPU (%) y RAM (MB)", []chartSeriesSpec{
		{Name: "CPU Local (%)", ColorHex: "D97706", CatRange: fmt.Sprintf("'Serie Temporal'!$A$2:$A$%d", lastTimeRow), ValRange: fmt.Sprintf("'Serie Temporal'!$G$2:$G$%d", lastTimeRow)},
		{Name: "RAM Local (MB)", ColorHex: "059669", CatRange: fmt.Sprintf("'Serie Temporal'!$A$2:$A$%d", lastTimeRow), ValRange: fmt.Sprintf("'Serie Temporal'!$H$2:$H$%d", lastTimeRow)},
	})
	chart3 := buildLineChartXML("Peticiones Enviadas y VUs Concurrentes", []chartSeriesSpec{
		{Name: "Enviadas", ColorHex: "7C3AED", CatRange: fmt.Sprintf("'Serie Temporal'!$A$2:$A$%d", lastTimeRow), ValRange: fmt.Sprintf("'Serie Temporal'!$B$2:$B$%d", lastTimeRow)},
		{Name: "VUs Activos", ColorHex: "EC4899", CatRange: fmt.Sprintf("'Serie Temporal'!$A$2:$A$%d", lastTimeRow), ValRange: fmt.Sprintf("'Serie Temporal'!$C$2:$C$%d", lastTimeRow)},
	})

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
  <Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>
  <Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/xl/worksheets/sheet3.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/>
  <Override PartName="/xl/drawings/drawing2.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/>
  <Override PartName="/xl/charts/chart1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>
  <Override PartName="/xl/charts/chart2.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>
  <Override PartName="/xl/charts/chart3.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`,
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <sheets>
    <sheet name="Resumen Ejecutivo" sheetId="1" r:id="rId1"/>
    <sheet name="Serie Temporal" sheetId="2" r:id="rId2"/>
    <sheet name="Peticiones" sheetId="3" r:id="rId3"/>
  </sheets>
</workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/>
  <Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet3.xml"/>
  <Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
</Relationships>`,
		"xl/styles.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <fonts count="4">
    <font><sz val="11"/><name val="Calibri"/></font>
    <font><b/><sz val="13"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font>
    <font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font>
    <font><b/><sz val="11"/><color rgb="FF1E293B"/><name val="Calibri"/></font>
  </fonts>
  <fills count="4">
    <fill><patternFill patternType="none"/></fill>
    <fill><patternFill patternType="gray125"/></fill>
    <fill><patternFill patternType="solid"><fgColor rgb="FFBE185D"/></patternFill></fill>
    <fill><patternFill patternType="solid"><fgColor rgb="FF1E293B"/></patternFill></fill>
  </fills>
  <borders count="2">
    <border><left/><right/><top/><bottom/><diagonal/></border>
    <border><left style="thin"><color rgb="FFE2E8F0"/></left><right style="thin"><color rgb="FFE2E8F0"/></right><top style="thin"><color rgb="FFE2E8F0"/></top><bottom style="thin"><color rgb="FFE2E8F0"/></bottom><diagonal/></border>
  </borders>
  <cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
  <cellXfs count="5">
    <xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>
    <xf numFmtId="0" fontId="1" fillId="2" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1"/>
    <xf numFmtId="0" fontId="2" fillId="3" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1"/>
    <xf numFmtId="0" fontId="3" fillId="0" borderId="1" xfId="0" applyFont="1" applyBorder="1"/>
    <xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyBorder="1"/>
  </cellXfs>
</styleSheet>`,
		"xl/worksheets/sheet1.xml": s1.String(),
		"xl/worksheets/sheet2.xml": s2.String(),
		"xl/worksheets/sheet3.xml": s3.String(),
		"xl/worksheets/_rels/sheet1.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/>
</Relationships>`,
		"xl/worksheets/_rels/sheet2.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing2.xml"/>
</Relationships>`,
		"xl/drawings/drawing1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <xdr:twoCellAnchor>
    <xdr:from><xdr:col>4</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>
    <xdr:to><xdr:col>13</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>15</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>
    <xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="2" name="Chart 1"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart"><c:chart r:id="rId1"/></a:graphicData></a:graphic></xdr:graphicFrame>
    <xdr:clientData/>
  </xdr:twoCellAnchor>
  <xdr:twoCellAnchor>
    <xdr:from><xdr:col>4</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>16</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>
    <xdr:to><xdr:col>13</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>30</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>
    <xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="3" name="Chart 2"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart"><c:chart r:id="rId2"/></a:graphicData></a:graphic></xdr:graphicFrame>
    <xdr:clientData/>
  </xdr:twoCellAnchor>
</xdr:wsDr>`,
		"xl/drawings/_rels/drawing1.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart" Target="../charts/chart1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart" Target="../charts/chart2.xml"/>
</Relationships>`,
		"xl/drawings/drawing2.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <xdr:twoCellAnchor>
    <xdr:from><xdr:col>9</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>
    <xdr:to><xdr:col>18</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>18</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>
    <xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="4" name="Chart 3"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart"><c:chart r:id="rId1"/></a:graphicData></a:graphic></xdr:graphicFrame>
    <xdr:clientData/>
  </xdr:twoCellAnchor>
</xdr:wsDr>`,
		"xl/drawings/_rels/drawing2.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart" Target="../charts/chart3.xml"/>
</Relationships>`,
		"xl/charts/chart1.xml": chart1,
		"xl/charts/chart2.xml": chart2,
		"xl/charts/chart3.xml": chart3,
	}

	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, name := range keys {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type chartSeriesSpec struct {
	Name     string
	ColorHex string
	CatRange string
	ValRange string
}

func buildLineChartXML(title string, series []chartSeriesSpec) string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString(`<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">`)
	sb.WriteString(`<c:chart>`)
	fmt.Fprintf(&sb, `<c:title><c:tx><c:rich><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="es-MX" sz="1200" b="1"/><a:t>%s</a:t></a:r></a:p></c:rich></c:tx><c:overlay val="0"/></c:title>`, xmlEsc(title))
	sb.WriteString(`<c:plotArea><c:layout/><c:lineChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
	for i, s := range series {
		fmt.Fprintf(&sb, `<c:ser><c:idx val="%d"/><c:order val="%d"/><c:tx><c:v>%s</c:v></c:tx><c:spPr><a:ln w="25400"><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:ln></c:spPr><c:marker><c:symbol val="circle"/><c:size val="4"/></c:marker><c:cat><c:numRef><c:f>%s</c:f></c:numRef></c:cat><c:val><c:numRef><c:f>%s</c:f></c:numRef></c:val></c:ser>`,
			i, i, xmlEsc(s.Name), s.ColorHex, xmlEsc(s.CatRange), xmlEsc(s.ValRange))
	}
	sb.WriteString(`<c:axId val="1001"/><c:axId val="1002"/></c:lineChart>`)
	sb.WriteString(`<c:catAx><c:axId val="1001"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="b"/><c:crossAx val="1002"/></c:catAx>`)
	sb.WriteString(`<c:valAx><c:axId val="1002"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="l"/><c:majorGridlines/><c:crossAx val="1001"/></c:valAx>`)
	sb.WriteString(`</c:plotArea><c:legend><c:legendPos val="b"/><c:overlay val="0"/></c:legend><c:plotVisOnly val="1"/></c:chart></c:chartSpace>`)
	return sb.String()
}

// ExportStressRunExcelBase64 loads a saved stress run (and sample exchanges) and returns its .xlsx workbook encoded as base64.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) ExportStressRunExcelBase64(projectID, runID string) (string, error) {
	report, err := s.GetStressRun(projectID, runID)
	if err != nil {
		return "", err
	}
	exchanges, _ := s.ListStressExchanges(projectID, runID, 0)
	raw, err := BuildStressExcelBytes(report, exchanges)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}

// ExportStressResultExcelBase64 exports an in-memory StressRunResult (and optional saved exchanges) as a base64 .xlsx workbook.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *StressService) ExportStressResultExcelBase64(result models.StressRunResult) (string, error) {
	var exchanges []models.StressExchange
	if result.ProjectID != "" && result.RunID != "" {
		exchanges, _ = s.ListStressExchanges(result.ProjectID, result.RunID, 0)
	}
	raw, err := BuildStressExcelBytes(&result, exchanges)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}
