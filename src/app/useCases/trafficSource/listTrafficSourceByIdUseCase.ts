import { UserGatewayDTO } from "../../../domain/gateways/user";
import { TrafficSourceRepository } from "../../../domain/repositories/trafficSource";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

class ListTrafficSourceByIdUseCase {
  constructor(
    private trafficSourceRepository: TrafficSourceRepository,
    private userGateway: UserGatewayDTO
  ) {}

  async execute(trafficSourceId: string, token: string) {
    const [trafficSource, user] = await Promise.all([
      this.trafficSourceRepository.findById(trafficSourceId),
      this.userGateway.findUnique(token),
    ]);

    if (!trafficSource) throw HttpAdapter.notFound("Traffic Source not found");
    await trafficSourceAccess.assertCanRead(trafficSource, user);
    return trafficSource.toJson(user.utc);
  }
}

export { ListTrafficSourceByIdUseCase };
