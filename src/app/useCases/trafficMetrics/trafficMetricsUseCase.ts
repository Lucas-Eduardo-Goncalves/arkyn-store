import { MetricsRange, TrafficMetricsDAL } from "../../../domain/dal/trafficMetrics";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import { MetricsPeriod, MetricsPeriodKey } from "../../services/metricsPeriod";
import { TrafficSourceAccess } from "../../services/trafficSourceAccess";

type TrafficMetricsInput = {
  trafficSourceId: string;
  period: MetricsPeriodKey;
};

// Shared steps of every per-traffic-source metric: resolve the user, check
// read access and translate the requested period into a query range.
abstract class TrafficMetricsUseCase {
  constructor(
    protected trafficMetricsDAL: TrafficMetricsDAL,
    protected trafficSourceAccess: TrafficSourceAccess,
    protected userGateway: UserGatewayDTO,
  ) {}

  protected async resolveContext(input: TrafficMetricsInput, token: string) {
    const user = await this.userGateway.findUnique(token);
    await this.trafficSourceAccess.ensureCanRead(input.trafficSourceId, user);

    const period = new MetricsPeriod(input.period, user.utc);

    const range: MetricsRange = {
      trafficSourceId: input.trafficSourceId,
      startDate: period.startDate,
      endDate: period.endDate,
    };

    const previousRange: MetricsRange = {
      trafficSourceId: input.trafficSourceId,
      startDate: period.previousStartDate,
      endDate: period.previousEndDate,
    };

    return { user, period, range, previousRange };
  }
}

export { TrafficMetricsUseCase, type TrafficMetricsInput };
