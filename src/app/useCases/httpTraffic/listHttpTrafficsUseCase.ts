import { UserGatewayDTO } from "../../../domain/gateways/user";
import { HttpTrafficRepository } from "../../../domain/repositories/httpTraffic";
import { TrafficSourceRepository } from "../../../domain/repositories/trafficSource";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { HttpMethod } from "../../../main/types/HttpMethod";
import { HttpTrafficSearchParams } from "../../search/httpTrafficSearchParams";
import { trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

type InputProps = {
  page?: number;
  pageLimit?: number;
  sort?: string | null;
  sortDirection?: "asc" | "desc";

  filter: {
    method?: HttpMethod;
    level?: "info" | "warning" | "fatal";
    trafficSourceId: string;
    status?: number;
    id?: string;
  };
};

class ListHttpTrafficsUseCase {
  constructor(
    private httpTrafficRepository: HttpTrafficRepository,
    private trafficSourceRepository: TrafficSourceRepository,
    private userGateway: UserGatewayDTO,
  ) {}

  async execute(input: InputProps, token: string) {
    const searchParams = new HttpTrafficSearchParams(input);

    const [trafficSource, httpTraffics, user] = await Promise.all([
      this.trafficSourceRepository.findById(input.filter.trafficSourceId),
      this.httpTrafficRepository.findAll(searchParams),
      this.userGateway.findUnique(token),
    ]);

    if (!trafficSource) {
      throw HttpAdapter.notFound("Traffic source not found");
    }

    await trafficSourceAccess.assertCanRead(trafficSource, user);

    return httpTraffics.toJson(user.utc);
  }
}

export { ListHttpTrafficsUseCase };
