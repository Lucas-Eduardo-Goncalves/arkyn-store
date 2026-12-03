import { TrafficMetricsDAL } from "../../../domain/dal/trafficMetrics";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import {
  MetricsPeriod,
  MetricsPeriodKey,
  percentage,
  round,
} from "../../services/metricsPeriod";

type InputProps = { period: MetricsPeriodKey };

// Lightweight counters for every traffic source the user can see
// (owned + accepted shares), used by the traffic sources listing.
class ListTrafficSourcesSummaryUseCase {
  constructor(
    private trafficMetricsDAL: TrafficMetricsDAL,
    private userGateway: UserGatewayDTO,
  ) {}

  async execute(input: InputProps, token: string) {
    const user = await this.userGateway.findUnique(token);
    const period = new MetricsPeriod(input.period, user.utc);

    const rows = await this.trafficMetricsDAL.getTrafficSourcesSummary(
      user.id,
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
    }));

    return { period: period.toJson(), trafficSources };
  }
}

export { ListTrafficSourcesSummaryUseCase };
