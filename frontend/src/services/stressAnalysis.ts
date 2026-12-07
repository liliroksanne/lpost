// Stress run analysis and real-time 5-tier performance rating with diagnostic cause explanation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
import type { StressLocalMetrics, StressMetricsTick, StressRunResult } from '@/models/workspace';

export type StressRatingGrade = 'excellent' | 'good' | 'medium' | 'poor' | 'very_poor';

export type StressRatingDetailKey =
  | 'optimal'
  | 'good_healthy'
  | 'good_latency'
  | 'good_errors'
  | 'rate_limited'
  | 'server_5xx'
  | 'errors_and_latency'
  | 'high_errors'
  | 'high_latency';

export interface StressRatingInput {
  completed: number;
  errorCount: number;
  p95LatencyMs: number;
  p99LatencyMs?: number;
  avgLatencyMs?: number;
  cancelled?: boolean;
  statusCounts?: Record<string, number>;
  local?: StressLocalMetrics;
  timeline?: StressMetricsTick[];
}

export interface StressRating {
  score: number;
  grade: StressRatingGrade;
  level: 1 | 2 | 3 | 4 | 5;
  reason: 'errors' | 'latency' | 'combined';
  detailKey: StressRatingDetailKey;
  detailParams: Record<string, string | number>;
  errorRate: number;
  localSaturated: boolean;
  provisional: boolean;
}

export function analyzeStress(run: StressRunResult) {
  const ticks = run.timeline.filter((tick) => tick.running);
  const local = run.timeline.flatMap((tick) => tick.local ? [tick.local] : []);
  const cpu = local.flatMap((sample) => sample.cpuPercent == null ? [] : [sample.cpuPercent]);
  const ram = local.filter((sample) => sample.ramTotalBytes != null && sample.ramUsedBytes != null);
  const peakCPU = cpu.length ? Math.max(...cpu) : null;
  const peakRam = ram.length ? Math.max(...ram.map((sample) => sample.ramUsedBytes!)) : null;
  const ramTotal = ram.at(-1)?.ramTotalBytes;
  const localPressure = cpu.filter((value) => value >= 90).length >= 3 ||
    ram.filter((sample) => (sample.ramUsedBytes ?? 0) >= 0.9 * (sample.ramTotalBytes ?? 1)).length >= 3;
  const remoteHTTP = run.remoteHttpFailures ?? Object.entries(run.statusCounts).reduce((count, [status, n]) =>
    count + (status === '429' || /^5\d\d$/.test(status) ? n : 0), 0);
  const network = local.at(-1);

  // Compare complete windows after the first five seconds; one lucky peak
  // is not evidence of a rate the target sustained.
  const windows: { rate: number; concurrency: number }[] = [];
  let base: StressMetricsTick | undefined;
  let inflight: number[] = [];
  for (const tick of ticks) {
    if (tick.elapsedMs < 5000) continue;
    if (tick.inFlight !== undefined) inflight.push(tick.inFlight);
    if (!base) {
      base = tick;
      continue;
    }
    if (tick.elapsedMs - base.elapsedMs < 5000) continue;
    const delta = tick.completed - base.completed;
    windows.push({ rate: delta * 1000 / (tick.elapsedMs - base.elapsedMs),
      concurrency: inflight.length ? Math.min(...inflight) : 0 });
    base = tick;
    inflight = [];
  }

  const floor = windows.length ? Math.min(...windows.map((window) => window.rate)) : 0;
  const ceiling = windows.length ? Math.max(...windows.map((window) => window.rate)) : 0;
  const stable = (run.targetType === 'api' || run.targetType === 'flow') && !run.cancelled && run.errorCount === 0 &&
    !localPressure && cpu.length >= 3 && ram.length >= 3 && windows.length >= 5 && floor > 0 && floor >= ceiling * 0.8;
  return {
    peakCPU, peakRam, ramTotal, localPressure, remoteHTTP,
    received: network?.networkReceivedBytes, sent: network?.networkSentBytes,
    sustainedRPS: stable ? Math.floor(floor * 10) / 10 : null,
    sustainedConcurrency: stable ? Math.min(...windows.map((window) => window.concurrency)) : null,
  };
}

// rateStress computes a 5-tier rating (excellent, good, medium, poor, very_poor) and a concrete cause explanation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export function rateStress(run: StressRatingInput, goalMs: number, allowLive = false): StressRating | null {
  if ((!allowLive && run.cancelled) || run.completed === 0 || !Number.isFinite(goalMs) || goalMs <= 0) return null;
  const errorRate = Math.min(100, Math.max(0, 100 * run.errorCount / run.completed));
  const reliability = Math.max(0, 100 - errorRate * 8);
  const latency = Math.max(0, 100 - Math.max(0, run.p95LatencyMs / goalMs - 1) * 35);
  const score = Math.floor(Math.min(reliability, latency));
  const grade: StressRatingGrade =
    score >= 90 ? 'excellent' :
    score >= 75 ? 'good' :
    score >= 55 ? 'medium' :
    score >= 30 ? 'poor' :
    'very_poor';
  const level: 1 | 2 | 3 | 4 | 5 =
    grade === 'excellent' ? 5 :
    grade === 'good' ? 4 :
    grade === 'medium' ? 3 :
    grade === 'poor' ? 2 :
    1;
  const reason: 'errors' | 'latency' | 'combined' =
    reliability === latency ? 'combined' : reliability < latency ? 'errors' : 'latency';

  // Inspect HTTP status distribution and local CPU/RAM saturation for actionable root-cause explanation.
  const statuses = run.statusCounts ?? {};
  const count429 = statuses['429'] ?? 0;
  let count5xx = 0;
  for (const [code, cnt] of Object.entries(statuses)) {
    if (/^5\d\d$/.test(code)) count5xx += cnt;
  }

  const latestLocal = run.local ?? run.timeline?.at(-1)?.local;
  const cpuSaturated = (latestLocal?.cpuPercent ?? 0) >= 90;
  const ramSaturated =
    latestLocal?.ramUsedBytes != null &&
    latestLocal?.ramTotalBytes != null &&
    latestLocal.ramTotalBytes > 0 &&
    latestLocal.ramUsedBytes / latestLocal.ramTotalBytes >= 0.9;
  const localSaturated = cpuSaturated || ramSaturated;

  const hasErrorIssue = reliability < 90;
  const hasLatencyIssue = latency < 90;
  let detailKey: StressRatingDetailKey;

  if (grade === 'excellent') {
    detailKey = 'optimal';
  } else if (grade === 'good') {
    if (reason === 'latency' && hasLatencyIssue) {
      detailKey = 'good_latency';
    } else if (reason === 'errors' && hasErrorIssue) {
      detailKey = 'good_errors';
    } else {
      detailKey = 'good_healthy';
    }
  } else if (hasErrorIssue && hasLatencyIssue) {
    detailKey = 'errors_and_latency';
  } else if (reason === 'errors') {
    if (count429 > 0 && count429 >= run.errorCount * 0.4) {
      detailKey = 'rate_limited';
    } else if (count5xx > 0 && count5xx >= run.errorCount * 0.4) {
      detailKey = 'server_5xx';
    } else {
      detailKey = 'high_errors';
    }
  } else {
    detailKey = 'high_latency';
  }

  const detailParams: Record<string, string | number> = {
    errors: errorRate.toFixed(1),
    errorCount: run.errorCount,
    completed: run.completed,
    p95: Math.round(run.p95LatencyMs),
    goal: Math.round(goalMs),
    count429,
    count5xx,
  };

  return {
    score,
    grade,
    level,
    reason,
    detailKey,
    detailParams,
    errorRate,
    localSaturated,
    provisional: run.completed < 20,
  };
}

// ratingBadgeClass maps a 5-tier StressRatingGrade to LPost's semantic badge class.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export function ratingBadgeClass(grade: StressRatingGrade): string {
  if (grade === 'excellent' || grade === 'good') return 'lp-badge-success';
  if (grade === 'medium' || grade === 'poor') return 'lp-badge-warning';
  return 'lp-badge-error';
}
