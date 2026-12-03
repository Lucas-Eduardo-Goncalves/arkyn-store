import { HttpTrafficRepository } from "../../../domain/repositories/httpTraffic";
import { TrafficSourceRepository } from "../../../domain/repositories/trafficSource";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { currentUser, trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

class DeleteHttpTrafficUseCase {
  constructor(
    private httpTrafficRepository: HttpTrafficRepository,
    private trafficSourceRepository: TrafficSourceRepository,
  ) {}

  async execute(httpTrafficId: string, token: string) {
    const httpTraffic =
      await this.httpTrafficRepository.findById(httpTrafficId);

    if (!httpTraffic) {
      throw HttpAdapter.notFound("Http traffic not found");
    }

    const trafficSource = await this.trafficSourceRepository.findById(
      httpTraffic.trafficSourceId,
    );

    if (!trafficSource) {
      throw HttpAdapter.notFound("Traffic source not found");
    }

    trafficSourceAccess.assertCanManage(trafficSource, await currentUser(token));

    await this.httpTrafficRepository.deleteHttpTraffic(httpTraffic.id);
  }
}

export { DeleteHttpTrafficUseCase };
