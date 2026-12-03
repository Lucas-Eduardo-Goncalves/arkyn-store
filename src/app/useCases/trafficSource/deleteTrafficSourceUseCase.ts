import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { TrafficSourceRepository } from "../../../domain/repositories/trafficSource";
import { currentUser, trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

class DeleteTrafficSourceUseCase {
  constructor(private trafficSourceRepository: TrafficSourceRepository) {}

  async execute(trafficSourceId: string, token: string) {
    const trafficSource =
      await this.trafficSourceRepository.findById(trafficSourceId);

    if (!trafficSource) {
      throw HttpAdapter.notFound("Traffic source not found");
    }

    trafficSourceAccess.assertCanManage(trafficSource, await currentUser(token));

    await this.trafficSourceRepository.deleteTrafficSource(trafficSource.id);
  }
}

export { DeleteTrafficSourceUseCase };
