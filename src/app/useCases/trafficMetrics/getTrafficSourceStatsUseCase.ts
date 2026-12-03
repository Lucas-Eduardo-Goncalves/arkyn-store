import { LogStatsDAL } from "../../../domain/dal/logStats";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import { FormatDateAdapter } from "../../../infra/adapters/formatDateAdapter";
import { round } from "../../services/metricsPeriod";
import { TrafficSourceAccess } from "../../services/trafficSourceAccess";

type InputProps = { trafficSourceId: string };

function formatMs(ms: number | null, utc: number) {
  if (ms === null || ms === undefined) return null;
  return FormatDateAdapter.format(new Date(ms), utc);
}

// Logs currently stored for a traffic source, by type and level. Reads the
// running counters (one row), so it is cheap whatever the volume.
class GetTrafficSourceStatsUseCase {
  constructor(
    private logStatsDAL: LogStatsDAL,
    private trafficSourceAccess: TrafficSourceAccess,
    private userGateway: UserGatewayDTO,
  ) {}

  async execute(input: InputProps, token: string) {
    const user = await this.userGateway.findUnique(token);
    await this.trafficSourceAccess.ensureCanRead(input.trafficSourceId, user);

    const stats = await this.logStatsDAL.findByTrafficSourceId(
      input.trafficSourceId,
    );

    const httpTotal = stats?.httpTrafficCount ?? 0;

    return {
      trafficSourceId: input.trafficSourceId,
      totalLogs: httpTotal + (stats?.coreLogCount ?? 0),
      httpTraffics: {
        total: httpTotal,
        info: stats?.httpTrafficInfo ?? 0,
        warning: stats?.httpTrafficWarning ?? 0,
        fatal: stats?.httpTrafficFatal ?? 0,
        avgLatency: httpTotal
          ? round((stats?.httpTrafficElapsedSum ?? 0) / httpTotal)
          : 0,
        lastAt: formatMs(stats?.lastHttpTrafficMs ?? null, user.utc),
      },
      coreLogs: {
        total: stats?.coreLogCount ?? 0,
        info: stats?.coreLogInfo ?? 0,
        warning: stats?.coreLogWarning ?? 0,
        fatal: stats?.coreLogFatal ?? 0,
        lastAt: formatMs(stats?.lastCoreLogMs ?? null, user.utc),
      },
      updatedAt: formatMs(stats?.updatedMs ?? null, user.utc),
    };
  }
}

export { GetTrafficSourceStatsUseCase };
