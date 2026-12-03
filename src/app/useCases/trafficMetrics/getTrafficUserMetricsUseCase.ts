import { percentage, round } from "../../services/metricsPeriod";
import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

type InputProps = TrafficMetricsInput & { limit: number };

class GetTrafficUserMetricsUseCase extends TrafficMetricsUseCase<InputProps> {
  protected async compute(
    input: InputProps,
    { period, range }: TrafficMetricsContext,
  ) {

    const [rows, totals] = await Promise.all([
      this.trafficMetricsDAL.getTrafficUsers(range, input.limit),
      this.trafficMetricsDAL.getTrafficUsersTotals(range),
    ]);

    const allRequests = totals.authenticatedRequests + totals.anonymousRequests;

    const users = rows.map((row) => {
      const errors = row.clientErrors + row.serverErrors;

      return {
        trafficUserId: row.trafficUserId,
        totalRequests: row.totalRequests,
        share: percentage(row.totalRequests, allRequests),
        clientErrors: row.clientErrors,
        serverErrors: row.serverErrors,
        errorRate: percentage(errors, row.totalRequests),
        avgLatency: round(row.avgLatency),
        lastSeenAt: period.formatInstant(row.lastSeenMs),
      };
    });

    return {
      period: period.toJson(),
      uniqueTrafficUsers: totals.uniqueTrafficUsers,
      authenticatedRequests: totals.authenticatedRequests,
      anonymousRequests: totals.anonymousRequests,
      authenticatedPercentage: percentage(
        totals.authenticatedRequests,
        allRequests,
      ),
      users,
    };
  }
}

export { GetTrafficUserMetricsUseCase };
