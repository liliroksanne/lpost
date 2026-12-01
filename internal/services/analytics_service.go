// Package services computes lightweight project API reliability and latency statistics for the Dashboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"errors"
	"math"
	"sort"
	"strings"

	"lpost/internal/models"
)

// ReorderAPIs persists drag-and-drop folder and sort_order updates for APIs inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) ReorderAPIs(projectID string, items []models.APIOrderItem) ([]models.APISummary, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	cleanItems := make([]models.APIOrderItem, 0, len(items))
	for i, it := range items {
		id := models.SlugifyName(it.ID)
		if id == "" {
			continue
		}
		order := it.SortOrder
		if order < 0 {
			order = i
		}
		cleanItems = append(cleanItems, models.APIOrderItem{
			ID:        id,
			Folder:    strings.TrimSpace(it.Folder),
			SortOrder: order,
		})
	}
	if err := s.apiRepo.ReorderAPIs(projID, cleanItems); err != nil {
		return nil, err
	}
	return s.apiRepo.ListAPISummaries(projID)
}

// GetProjectAnalytics aggregates pass/fail counts, latency percentiles, status buckets, and per-API metrics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *APIService) GetProjectAnalytics(projectID, apiID string) (*models.DashboardAnalytics, error) {
	projID := models.SlugifyName(projectID)
	if projID == "" {
		return nil, errors.New("project id is required")
	}
	filterAPI := models.SlugifyName(apiID)

	rows, err := s.apiRepo.ListAnalyticsRows(projID, filterAPI, 2000)
	if err != nil {
		return nil, err
	}

	analytics := &models.DashboardAnalytics{
		ProjectID:   projID,
		FilterAPIID: filterAPI,
		StatusGroups: map[string]int{
			"2xx":     0,
			"3xx":     0,
			"4xx":     0,
			"5xx":     0,
			"network": 0,
		},
		RecentPoints: []models.DashboardLatencyPoint{},
		PerAPI:       []models.EndpointStat{},
	}

	if len(rows) == 0 {
		return analytics, nil
	}

	type apiAccum struct {
		stat     models.EndpointStat
		totalLat int64
	}
	byAPI := make(map[string]*apiAccum)
	latencies := make([]int64, 0, len(rows))
	var sumLat int64

	for idx, r := range rows {
		approved := r.ErrorText == "" && r.StatusCode >= 200 && r.StatusCode < 400 && r.AssertionsPass
		analytics.TotalRuns++
		if approved {
			analytics.ApprovedRuns++
		} else {
			analytics.ErrorRuns++
		}

		switch {
		case r.ErrorText != "" || r.StatusCode == 0:
			analytics.StatusGroups["network"]++
		case r.StatusCode >= 200 && r.StatusCode < 300:
			analytics.StatusGroups["2xx"]++
		case r.StatusCode >= 300 && r.StatusCode < 400:
			analytics.StatusGroups["3xx"]++
		case r.StatusCode >= 400 && r.StatusCode < 500:
			analytics.StatusGroups["4xx"]++
		default:
			analytics.StatusGroups["5xx"]++
		}

		latencies = append(latencies, r.LatencyMs)
		sumLat += r.LatencyMs

		if idx < 40 {
			analytics.RecentPoints = append(analytics.RecentPoints, models.DashboardLatencyPoint{
				ExecutedAt: r.ExecutedAt,
				APIID:      r.APIID,
				APIName:    r.APIName,
				Method:     r.Method,
				StatusCode: r.StatusCode,
				LatencyMs:  r.LatencyMs,
				Approved:   approved,
			})
		}

		key := r.APIID
		if key == "" {
			key = r.APIName
		}
		acc, ok := byAPI[key]
		if !ok {
			acc = &apiAccum{
				stat: models.EndpointStat{
					APIID:          r.APIID,
					APIName:        r.APIName,
					Method:         r.Method,
					MinLatencyMs:   r.LatencyMs,
					MaxLatencyMs:   r.LatencyMs,
					LastStatusCode: r.StatusCode,
					LastExecutedAt: r.ExecutedAt,
				},
			}
			byAPI[key] = acc
		}
		acc.stat.TotalRuns++
		if approved {
			acc.stat.ApprovedRuns++
		} else {
			acc.stat.ErrorRuns++
		}
		acc.totalLat += r.LatencyMs
		if r.LatencyMs < acc.stat.MinLatencyMs {
			acc.stat.MinLatencyMs = r.LatencyMs
		}
		if r.LatencyMs > acc.stat.MaxLatencyMs {
			acc.stat.MaxLatencyMs = r.LatencyMs
		}
	}

	// Reverse recent points so sparkline flows chronologically left-to-right.
	for i, j := 0, len(analytics.RecentPoints)-1; i < j; i, j = i+1, j-1 {
		analytics.RecentPoints[i], analytics.RecentPoints[j] = analytics.RecentPoints[j], analytics.RecentPoints[i]
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	analytics.MinLatencyMs = latencies[0]
	analytics.MaxLatencyMs = latencies[len(latencies)-1]
	analytics.AvgLatencyMs = math.Round((float64(sumLat)/float64(len(latencies)))*10) / 10
	p95Idx := int(math.Ceil(float64(len(latencies))*0.95)) - 1
	if p95Idx < 0 {
		p95Idx = 0
	}
	if p95Idx >= len(latencies) {
		p95Idx = len(latencies) - 1
	}
	analytics.P95LatencyMs = latencies[p95Idx]
	analytics.SuccessRatePct = math.Round((float64(analytics.ApprovedRuns)/float64(analytics.TotalRuns))*1000) / 10

	for _, acc := range byAPI {
		if acc.stat.TotalRuns > 0 {
			acc.stat.AvgLatencyMs = math.Round((float64(acc.totalLat)/float64(acc.stat.TotalRuns))*10) / 10
			acc.stat.SuccessRatePct = math.Round((float64(acc.stat.ApprovedRuns)/float64(acc.stat.TotalRuns))*1000) / 10
		}
		analytics.PerAPI = append(analytics.PerAPI, acc.stat)
	}
	sort.Slice(analytics.PerAPI, func(i, j int) bool {
		if analytics.PerAPI[i].TotalRuns != analytics.PerAPI[j].TotalRuns {
			return analytics.PerAPI[i].TotalRuns > analytics.PerAPI[j].TotalRuns
		}
		return analytics.PerAPI[i].APIName < analytics.PerAPI[j].APIName
	})

	return analytics, nil
}
