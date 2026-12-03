import { UserGatewayDTO } from "../../../domain/gateways/user";
import { SharedTrafficSourceRepository } from "../../../domain/repositories/sharedTrafficSource";
import { FormatDateAdapter } from "../../../infra/adapters/formatDateAdapter";
import { trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

// Who a traffic source is shared with. The owner sees every invite
// (pending, accepted, rejected); collaborators only see who has access.
class ListTrafficSourceCollaboratorsUseCase {
  constructor(
    private sharedTrafficSourceRepository: SharedTrafficSourceRepository,
    private userGateway: UserGatewayDTO,
  ) {}

  async execute(trafficSourceId: string, token: string) {
    const user = await this.userGateway.findUnique(token);
    const trafficSource = await trafficSourceAccess.ensureCanRead(
      trafficSourceId,
      user,
    );

    const canManage = trafficSourceAccess.isOwner(trafficSource, user);

    const shares =
      await this.sharedTrafficSourceRepository.findAllByTrafficSourceId(
        trafficSourceId,
      );

    // Shares come newest first. A declined invite can be sent again, which
    // creates a new row: keep only the latest invite of each person.
    const seen = new Set<string>();
    const latestShares = shares.filter((share) => {
      if (seen.has(share.sharedWithId)) return false;
      seen.add(share.sharedWithId);
      return true;
    });

    const collaborators = latestShares
      .filter((share) => canManage || share.status === "accepted")
      .map((share) => ({
        id: share.id,
        userId: share.sharedWithId,
        email: share.sharedWithEmail,
        name: share.sharedWithName,
        permission: share.permission,
        status: share.status,
        isMe: share.sharedWithId === user.id,
        invitedAt: FormatDateAdapter.format(share.createdAt, user.utc),
        updatedAt: FormatDateAdapter.format(share.updatedAt, user.utc),
      }));

    return {
      trafficSourceId,
      ownerId: trafficSource.userId,
      canManage,
      collaborators,
    };
  }
}

export { ListTrafficSourceCollaboratorsUseCase };
