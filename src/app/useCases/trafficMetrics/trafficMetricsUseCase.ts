import { MetricsRange, TrafficMetricsDAL } from "../../../domain/dal/trafficMetrics";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import { User } from "../../../domain/views/user";
import { metricsCache } from "../../services/metricsCache";
import { MetricsPeriod, MetricsPeriodKey } from "../../services/metricsPeriod";
import { TrafficSourceAccess } from "../../services/trafficSourceAccess";

type TrafficMetricsInput = {
  trafficSourceId: string;
  period: MetricsPeriodKey;
};

type TrafficMetricsContext = {
  user: User;
  period: MetricsPeriod;
  range: MetricsRange;
  previousRange: MetricsRange;
};

// Shared steps of every per-traffic-source metric: resolve the user, check
// read access, translate the period into a query range and serve the result
// from the metrics cache when an identical query ran recently. Subclasses
// only implement `compute`.
abstract class TrafficMetricsUseCase<
  Input extends TrafficMetricsInput = TrafficMetricsInput,
  Output = unknown,
> {
  constructor(
    protected trafficMetricsDAL: TrafficMetricsDAL,
    protected trafficSourceAccess: TrafficSourceAccess,
    protected userGateway: UserGatewayDTO,
  ) {}

  protected abstract compute(
    input: Input,
    context: TrafficMetricsContext,
  ): Promise<Output>;

  async execute(input: Input, token: string): Promise<Output> {
    const [context, version] = await Promise.all([
      this.resolveContext(input, token),
      this.trafficMetricsDAL.getDataVersion(input.trafficSourceId),
    ]);

    // The result only depends on the query and the user's time zone (labels
    // and bucket alignment), never on who asked once access is granted.
    const key = [
      this.constructor.name,
      context.period.utcMinutes,
      JSON.stringify(input),
    ].join("|");

    return metricsCache.remember(
      key,
      input.period,
      () => this.compute(input, context),
      version,
    );
  }

  protected async resolveContext(
    input: TrafficMetricsInput,
    token: string,
  ): Promise<TrafficMetricsContext> {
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

export {
  TrafficMetricsUseCase,
  type TrafficMetricsContext,
  type TrafficMetricsInput,
};
