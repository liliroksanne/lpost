import type { StressMetricsTick, StressRunResult } from '@/models/workspace';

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

export function rateStress(run: StressRunResult, goalMs: number) {
  if (run.cancelled || run.completed === 0 || !Number.isFinite(goalMs) || goalMs <= 0) return null;
  const errorRate = Math.min(100, Math.max(0, 100 * run.errorCount / run.completed));
  const reliability = Math.max(0, 100 - errorRate * 10);
  const latency = Math.max(0, 100 - Math.max(0, run.p95LatencyMs / goalMs - 1) * 40);
  const score = Math.floor(Math.min(reliability, latency));
  const grade = score >= 95 ? 'excellent' : score >= 80 ? 'good' : score >= 60 ? 'poor' : 'terrible';
  const reason = reliability === latency ? 'combined' : reliability < latency ? 'errors' : 'latency';
  return { score, grade, reason, errorRate, provisional: run.completed < 20 };
}

