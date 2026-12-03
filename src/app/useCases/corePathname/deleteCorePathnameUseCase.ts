import { CorePathnameRepository } from "../../../domain/repositories/corePathname";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { currentUser, trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

class DeleteCorePathnameUseCase {
  constructor(private corePathnameRepository: CorePathnameRepository) {}

  async execute(corePathnameId: string, token: string) {
    const corePathname = await this.corePathnameRepository.findById(
      corePathnameId
    );

    if (!corePathname) {
      throw HttpAdapter.notFound("Core pathname not found");
    }

    await trafficSourceAccess.ensureCanManage(
      corePathname.trafficSourceId,
      await currentUser(token),
    );

    await this.corePathnameRepository.deleteCorePathname(corePathname.id);
  }
}

export { DeleteCorePathnameUseCase };
