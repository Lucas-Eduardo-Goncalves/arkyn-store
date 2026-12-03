import { z } from "zod";
import { METRICS_PERIOD_KEYS } from "../../../app/services/metricsPeriod";

const periodSchema = z.enum(METRICS_PERIOD_KEYS).default("24h");

function limitSchema(defaultValue: number, max: number) {
  return z
    .string()
    .optional()
    .transform((val) => (val ? Number(val) : defaultValue))
    .pipe(
      z
        .number()
        .int("Limit must be an integer")
        .min(1, "Limit must be at least 1")
        .max(max, `Limit must be at most ${max}`),
    );
}

const trafficMetricsSchema = z.object({
  trafficSourceId: z.uuid("Invalid traffic source id format"),
  period: periodSchema,
});

const trafficHeatmapMetricsSchema = trafficMetricsSchema.extend({
  period: z.enum(METRICS_PERIOD_KEYS).default("7d"),
});

const pathnameMetricsSchema = trafficMetricsSchema.extend({
  orderBy: z
    .enum(["requests", "errors", "errorRate", "latency"])
    .default("requests"),
  limit: limitSchema(10, 50),
});

const trafficUserMetricsSchema = trafficMetricsSchema.extend({
  limit: limitSchema(10, 50),
});

const trafficSourceStatsSchema = z.object({
  trafficSourceId: z.uuid("Invalid traffic source id format"),
});

const trafficSourcesSummarySchema = z.object({
  period: periodSchema,
});

export {
  pathnameMetricsSchema,
  trafficHeatmapMetricsSchema,
  trafficMetricsSchema,
  trafficSourcesSummarySchema,
  trafficSourceStatsSchema,
  trafficUserMetricsSchema,
};
