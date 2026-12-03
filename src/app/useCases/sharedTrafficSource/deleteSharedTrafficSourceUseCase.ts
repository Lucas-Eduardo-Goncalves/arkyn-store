import { UserGatewayDTO } from "../../../domain/gateways/user";
import { SharedTrafficSourceRepository } from "../../../domain/repositories/sharedTrafficSource";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

// Removes a collaborator (owner) or leaves a shared traffic source (the
// collaborator itself). Also cancels pending invites.
class DeleteSharedTrafficSourceUseCase {
  constructor(
    private sharedTrafficSourceRepository: SharedTrafficSourceRepository,
    private userGateway: UserGatewayDTO,
  ) {}

  async execute(sharedTrafficSourceId: string, token: string) {
    const [share, user] = await Promise.all([
      this.sharedTrafficSourceRepository.findById(sharedTrafficSourceId),
      this.userGateway.findUnique(token),
    ]);

    if (!share) throw HttpAdapter.notFound("Traffic source share not found");

    const isOwner = trafficSourceAccess.isOwner(share.trafficSource, user);
    const isCollaborator = share.sharedWithId === user.id;

    if (!isOwner && !isCollaborator) {
      throw HttpAdapter.forbidden("Only the owner can remove collaborators");
    }

    await this.sharedTrafficSourceRepository.deleteSharedTrafficSource(share.id);
  }
}

export { DeleteSharedTrafficSourceUseCase };
