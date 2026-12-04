import { TrafficMetricsDAL } from "../../../domain/dal/trafficMetrics";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import { metricsCache } from "../../services/metricsCache";
import {
  MetricsPeriod,
  MetricsPeriodKey,
  percentage,
  round,
} from "../../services/metricsPeriod";

type InputProps = { period: MetricsPeriodKey };

// Lightweight counters for every traffic source the user can see
// (owned + accepted shares), used by the traffic sources listing. Served
// from the hourly aggregates + running counters, never from a full scan.
class ListTrafficSourcesSummaryUseCase {
  constructor(
    private trafficMetricsDAL: TrafficMetricsDAL,
    private userGateway: UserGatewayDTO,
  ) {}

  async execute(input: InputProps, token: string) {
    const [user, version] = await Promise.all([
      this.userGateway.findUnique(token),
      this.trafficMetricsDAL.getDataVersion(null),
    ]);

    // Visibility depends on the user, so the cache entry is per user.
    const key = ["ListTrafficSourcesSummary", user.id, user.utc, input.period];

    return metricsCache.remember(
      key.join("|"),
      input.period,
      () => this.compute(input, user.id, user.utc),
      version,
    );
  }

  private async compute(input: InputProps, userId: string, utc: number) {
    const period = new MetricsPeriod(input.period, utc);

    const rows = await this.trafficMetricsDAL.getTrafficSourcesSummary(
      userId,
      period.startDate,
      period.endDate,
    );

    const trafficSources = rows.map((row) => ({
      trafficSourceId: row.trafficSourceId,
      totalRequests: row.totalRequests,
      clientErrors: row.clientErrors,
      serverErrors: row.serverErrors,
      fatal: row.fatalCount,
      errorRate: percentage(
        row.clientErrors + row.serverErrors,
        row.totalRequests,
      ),
      avgLatency: round(row.avgLatency),
      lastTrafficAt: period.formatInstant(row.lastTrafficMs),
      // Logs currently stored, whatever the period.
      stored: {
        httpTraffics: row.storedHttpTraffics,
        warning: row.storedWarning,
        fatal: row.storedFatal,
        coreLogs: row.storedCoreLogs,
      },
    }));

    return { period: period.toJson(), trafficSources };
  }
}

export { ListTrafficSourcesSummaryUseCase };
