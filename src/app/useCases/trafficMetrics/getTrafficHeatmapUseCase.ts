import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

class GetTrafficHeatmapUseCase extends TrafficMetricsUseCase {
  protected async compute(
    input: TrafficMetricsInput,
    { period, range }: TrafficMetricsContext,
  ) {

    const rows = await this.trafficMetricsDAL.getHeatmap(
      range,
      period.utcMinutes,
    );

    const totals = new Map(
      rows.map((row) => [`${row.weekday}-${row.hour}`, row.totalRequests]),
    );

    // weekday: 0 = Sunday ... 6 = Saturday, in the user's time zone.
    const cells = Array.from({ length: 7 * 24 }, (_, index) => {
      const weekday = Math.floor(index / 24);
      const hour = index % 24;
      return {
        weekday,
        hour,
        totalRequests: totals.get(`${weekday}-${hour}`) ?? 0,
      };
    });

    const total = rows.reduce((sum, row) => sum + row.totalRequests, 0);
    const busiest = cells.reduce<(typeof cells)[number] | null>(
      (max, cell) =>
        cell.totalRequests > (max?.totalRequests ?? 0) ? cell : max,
      null,
    );

    return {
      period: period.toJson(),
      total,
      max: busiest?.totalRequests ?? 0,
      busiest,
      cells,
    };
  }
}

export { GetTrafficHeatmapUseCase };
