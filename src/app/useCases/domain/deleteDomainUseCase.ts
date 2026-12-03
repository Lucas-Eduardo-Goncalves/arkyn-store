import { DomainRepository } from "../../../domain/repositories/domain";
import { TrafficSourceRepository } from "../../../domain/repositories/trafficSource";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { currentUser, trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

class DeleteDomainUseCase {
  constructor(
    private domainRepository: DomainRepository,
    private trafficSourceRepository: TrafficSourceRepository,
  ) {}

  async execute(domainId: string, token: string) {
    const domain = await this.domainRepository.findById(domainId);

    if (!domain) {
      throw HttpAdapter.notFound("Domain not found");
    }

    const trafficSource = await this.trafficSourceRepository.findById(
      domain.trafficSourceId,
    );

    if (!trafficSource) {
      throw HttpAdapter.notFound("Traffic source not found");
    }

    trafficSourceAccess.assertCanManage(trafficSource, await currentUser(token));

    await this.domainRepository.deleteDomain(domain.id);
  }
}

export { DeleteDomainUseCase };
