import { UserGatewayDTO } from "../../../domain/gateways/user";
import { CorePathnameRepository } from "../../../domain/repositories/corePathname";
import { CorePathnameSearchParams } from "../../search/corePathnameSearchParams";
import { trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

type InputProps = {
  page?: number;
  pageLimit?: number;
  sort?: string | null;
  sortDirection?: "asc" | "desc";

  filter: {
    trafficSourceId: string;
  };
};

class ListCorePathnamesUseCase {
  constructor(
    private corePathnameRepository: CorePathnameRepository,
    private userGateway: UserGatewayDTO
  ) {}

  async execute(input: InputProps, token: string) {
    const searchParams = new CorePathnameSearchParams(input);

    const user = await this.userGateway.findUnique(token);
    await trafficSourceAccess.ensureCanRead(input.filter.trafficSourceId, user);

    const corePathnames =
      await this.corePathnameRepository.findAll(searchParams);

    return corePathnames.toJson(user.utc);
  }
}

export { ListCorePathnamesUseCase };
