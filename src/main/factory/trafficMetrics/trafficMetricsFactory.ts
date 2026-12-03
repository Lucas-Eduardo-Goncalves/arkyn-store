import { ZodType } from "zod";

import { TrafficSourceAccess } from "../../../app/services/trafficSourceAccess";
import { GetDomainMetricsUseCase } from "../../../app/useCases/trafficMetrics/getDomainMetricsUseCase";
import { GetLatencyDistributionUseCase } from "../../../app/useCases/trafficMetrics/getLatencyDistributionUseCase";
import { GetMethodMetricsUseCase } from "../../../app/useCases/trafficMetrics/getMethodMetricsUseCase";
import { GetPathnameMetricsUseCase } from "../../../app/useCases/trafficMetrics/getPathnameMetricsUseCase";
import { GetStatusCodeMetricsUseCase } from "../../../app/useCases/trafficMetrics/getStatusCodeMetricsUseCase";
import { GetTrafficHeatmapUseCase } from "../../../app/useCases/trafficMetrics/getTrafficHeatmapUseCase";
import { GetTrafficSourceStatsUseCase } from "../../../app/useCases/trafficMetrics/getTrafficSourceStatsUseCase";
import { GetTrafficOverviewUseCase } from "../../../app/useCases/trafficMetrics/getTrafficOverviewUseCase";
import { GetTrafficTimelineUseCase } from "../../../app/useCases/trafficMetrics/getTrafficTimelineUseCase";
import { GetTrafficUserMetricsUseCase } from "../../../app/useCases/trafficMetrics/getTrafficUserMetricsUseCase";
import { ListTrafficSourcesSummaryUseCase } from "../../../app/useCases/trafficMetrics/listTrafficSourcesSummaryUseCase";
import { TrafficMetricsController } from "../../../infra/controllers/trafficMetrics/trafficMetricsController";
import { PrismaLogStatsDAL } from "../../../infra/dal/logStats";
import { PrismaTrafficMetricsDAL } from "../../../infra/dal/trafficMetrics";
import { UserGateway } from "../../../infra/gateways/user";
import { PrismaSharedTrafficSourceRepository } from "../../../infra/repositories/sharedTrafficSource";
import { PrismaTrafficSourceRepository } from "../../../infra/repositories/trafficSource";
import {
  pathnameMetricsSchema,
  trafficHeatmapMetricsSchema,
  trafficMetricsSchema,
  trafficSourcesSummarySchema,
  trafficSourceStatsSchema,
  trafficUserMetricsSchema,
} from "../../../infra/schemas/internal/trafficMetrics";
import { RouteDTO } from "../../types/RouteDTO";

const prismaTrafficMetricsDAL = new PrismaTrafficMetricsDAL();
const userGateway = new UserGateway();
const trafficSourceAccess = new TrafficSourceAccess(
  new PrismaTrafficSourceRepository(),
  new PrismaSharedTrafficSourceRepository(),
);

function toHandler<Schema extends ZodType>(
  useCase: ConstructorParameters<typeof TrafficMetricsController<Schema>>[0],
  schema: Schema,
) {
  const controller = new TrafficMetricsController(useCase, schema);
  return { handle: (route: RouteDTO) => controller.handle(route) };
}

const metricsDeps = [
  prismaTrafficMetricsDAL,
  trafficSourceAccess,
  userGateway,
] as const;

const getTrafficOverview = toHandler(
  new GetTrafficOverviewUseCase(...metricsDeps),
  trafficMetricsSchema,
);

const getTrafficTimeline = toHandler(
  new GetTrafficTimelineUseCase(...metricsDeps),
  trafficMetricsSchema,
);

const getStatusCodeMetrics = toHandler(
  new GetStatusCodeMetricsUseCase(...metricsDeps),
  trafficMetricsSchema,
);

const getMethodMetrics = toHandler(
  new GetMethodMetricsUseCase(...metricsDeps),
  trafficMetricsSchema,
);

const getPathnameMetrics = toHandler(
  new GetPathnameMetricsUseCase(...metricsDeps),
  pathnameMetricsSchema,
);

const getDomainMetrics = toHandler(
  new GetDomainMetricsUseCase(...metricsDeps),
  trafficMetricsSchema,
);

const getLatencyDistribution = toHandler(
  new GetLatencyDistributionUseCase(...metricsDeps),
  trafficMetricsSchema,
);

const getTrafficHeatmap = toHandler(
  new GetTrafficHeatmapUseCase(...metricsDeps),
  trafficHeatmapMetricsSchema,
);

const getTrafficUserMetrics = toHandler(
  new GetTrafficUserMetricsUseCase(...metricsDeps),
  trafficUserMetricsSchema,
);

const listTrafficSourcesSummary = toHandler(
  new ListTrafficSourcesSummaryUseCase(prismaTrafficMetricsDAL, userGateway),
  trafficSourcesSummarySchema,
);

const getTrafficSourceStats = toHandler(
  new GetTrafficSourceStatsUseCase(
    new PrismaLogStatsDAL(),
    trafficSourceAccess,
    userGateway,
  ),
  trafficSourceStatsSchema,
);

export {
  getDomainMetrics,
  getLatencyDistribution,
  getMethodMetrics,
  getPathnameMetrics,
  getStatusCodeMetrics,
  getTrafficHeatmap,
  getTrafficOverview,
  getTrafficSourceStats,
  getTrafficTimeline,
  getTrafficUserMetrics,
  listTrafficSourcesSummary,
};
