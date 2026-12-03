import { Hono } from "hono";

import { RouteAdapter } from "../../infra/adapters/routeAdapter";
import {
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
} from "../factory/trafficMetrics/trafficMetricsFactory";

const trafficMetricsRoutes = new Hono();
const { adaptRoute } = new RouteAdapter();

trafficMetricsRoutes.get("/traffic-sources/summary", async (c) =>
  adaptRoute(c, listTrafficSourcesSummary.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/overview", async (c) =>
  adaptRoute(c, getTrafficOverview.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/stats", async (c) =>
  adaptRoute(c, getTrafficSourceStats.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/timeline", async (c) =>
  adaptRoute(c, getTrafficTimeline.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/status-codes", async (c) =>
  adaptRoute(c, getStatusCodeMetrics.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/methods", async (c) =>
  adaptRoute(c, getMethodMetrics.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/pathnames", async (c) =>
  adaptRoute(c, getPathnameMetrics.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/domains", async (c) =>
  adaptRoute(c, getDomainMetrics.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/latency-distribution", async (c) =>
  adaptRoute(c, getLatencyDistribution.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/heatmap", async (c) =>
  adaptRoute(c, getTrafficHeatmap.handle)
);

trafficMetricsRoutes.get("/:trafficSourceId/traffic-users", async (c) =>
  adaptRoute(c, getTrafficUserMetrics.handle)
);

export { trafficMetricsRoutes };
