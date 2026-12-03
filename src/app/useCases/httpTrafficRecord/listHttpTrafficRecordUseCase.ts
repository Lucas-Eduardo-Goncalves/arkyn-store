import { HttpTrafficRecordDAL } from "../../../domain/dal/httpTrafficRecord";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import { trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

class ListHttpTrafficRecordUseCase {
  constructor(
    private httpTrafficRecordDAL: HttpTrafficRecordDAL,
    private userGateway: UserGatewayDTO
  ) {}

  async execute(httpTrafficId: string, token: string) {
    const [httpTrafficRecord, user] = await Promise.all([
      this.httpTrafficRecordDAL.findById(httpTrafficId),
      this.userGateway.findUnique(token),
    ]);

    if (!httpTrafficRecord) return null;
    await trafficSourceAccess.ensureCanRead(
      httpTrafficRecord._httpTraffic.trafficSourceId,
      user,
    );
    return httpTrafficRecord.toJson(user.utc);
  }
}

export { ListHttpTrafficRecordUseCase };
