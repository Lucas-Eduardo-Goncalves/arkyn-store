import { APDEX_THRESHOLD_MS } from "../../../domain/dal/trafficMetrics";
import { percentage, percentageChange, round } from "../../services/metricsPeriod";
import { TrafficMetricsInput, TrafficMetricsUseCase } from "./trafficMetricsUseCase";

type HealthStatus = "idle" | "healthy" | "degraded" | "critical";

class GetTrafficOverviewUseCase extends TrafficMetricsUseCase {
  async execute(input: TrafficMetricsInput, token: string) {
    const { period, range, previousRange } = await this.resolveContext(
      input,
      token,
    );

    const [current, previous, lastTrafficMs] = await Promise.all([
      this.trafficMetricsDAL.getOverview(range),
      this.trafficMetricsDAL.getPeriodTotals(previousRange),
      this.trafficMetricsDAL.getLastTrafficMs(input.trafficSourceId),
    ]);

    const totalErrors = current.clientErrors + current.serverErrors;
    const previousErrors = previous.clientErrors + previous.serverErrors;

    const errorRate = percentage(totalErrors, current.totalRequests);
    const serverErrorRate = percentage(
      current.serverErrors,
      current.totalRequests,
    );
    const previousErrorRate = percentage(
      previousErrors,
      previous.totalRequests,
    );

    const frustrated =
      current.totalRequests - current.apdexSatisfied - current.apdexTolerating;

    const apdexScore = current.totalRequests
      ? round(
          (current.apdexSatisfied + current.apdexTolerating / 2) /
            current.totalRequests,
        )
      : null;

    return {
      period: period.toJson(),
      requests: {
        total: current.totalRequests,
        previousTotal: previous.totalRequests,
        change: percentageChange(current.totalRequests, previous.totalRequests),
        perMinute: round(current.totalRequests / period.durationMinutes),
        success: current.successRequests,
      },
      errors: {
        client: current.clientErrors,
        server: current.serverErrors,
        total: totalErrors,
        errorRate,
        serverErrorRate,
        previousErrorRate,
        // Percentage points, so a 0% baseline is still comparable.
        errorRateChange: previous.totalRequests
          ? round(errorRate - previousErrorRate)
          : null,
      },
      levels: {
        info: current.infoCount,
        warning: current.warningCount,
        fatal: current.fatalCount,
        previousFatal: previous.fatalCount,
        fatalChange: percentageChange(current.fatalCount, previous.fatalCount),
      },
      latency: {
        avg: round(current.avgLatency),
        p50: round(current.p50Latency),
        p95: round(current.p95Latency),
        p99: round(current.p99Latency),
        max: current.maxLatency,
        previousAvg: round(previous.avgLatency),
        avgChange: percentageChange(current.avgLatency, previous.avgLatency),
      },
      apdex: {
        score: apdexScore,
        thresholdMs: APDEX_THRESHOLD_MS,
        satisfied: current.apdexSatisfied,
        tolerating: current.apdexTolerating,
        frustrated,
      },
      coverage: {
        uniqueTrafficUsers: current.uniqueTrafficUsers,
        activePathnames: current.uniquePathnames,
        activeDomains: current.uniqueDomains,
      },
      lastTrafficAt: period.formatInstant(lastTrafficMs),
      health: this.computeHealth({
        totalRequests: current.totalRequests,
        serverErrorRate,
        apdexScore,
        p95Latency: current.p95Latency,
      }),
    };
  }

  private computeHealth(props: {
    totalRequests: number;
    serverErrorRate: number;
    apdexScore: number | null;
    p95Latency: number;
  }): { status: HealthStatus; reasons: string[] } {
    if (!props.totalRequests) {
      return { status: "idle", reasons: ["No traffic in the selected period"] };
    }

    const critical: string[] = [];
    const degraded: string[] = [];
    const apdex = props.apdexScore ?? 1;

    if (props.serverErrorRate >= 5)
      critical.push(`Server error rate at ${props.serverErrorRate}%`);
    else if (props.serverErrorRate >= 1)
      degraded.push(`Server error rate at ${props.serverErrorRate}%`);

    if (apdex < 0.5) critical.push(`Apdex score at ${apdex}`);
    else if (apdex < 0.85) degraded.push(`Apdex score at ${apdex}`);

    if (props.p95Latency > 2000)
      degraded.push(`p95 latency at ${round(props.p95Latency, 0)}ms`);

    if (critical.length) {
      return { status: "critical", reasons: [...critical, ...degraded] };
    }

    if (degraded.length) return { status: "degraded", reasons: degraded };

    return { status: "healthy", reasons: [] };
  }
}

export { GetTrafficOverviewUseCase };
