import { TrafficSource } from "../../domain/entities/trafficSource";
import { SharedTrafficSourceRepository } from "../../domain/repositories/sharedTrafficSource";
import { TrafficSourceRepository } from "../../domain/repositories/trafficSource";
import { User } from "../../domain/views/user";
import { HttpAdapter } from "../../infra/adapters/httpAdapter";

// Who can do what with a traffic source:
// - read (logs, metrics, settings): the owner, admins and users with an
//   accepted share (shares are always read-only);
// - manage (change or delete anything): only the owner and admins.
class TrafficSourceAccess {
  constructor(
    private trafficSourceRepository: TrafficSourceRepository,
    private sharedTrafficSourceRepository: SharedTrafficSourceRepository,
  ) {}

  isOwner(trafficSource: TrafficSource, user: User) {
    return trafficSource.userId === user.id || user.role === "admin";
  }

  private async findOrFail(trafficSourceId: string) {
    const trafficSource =
      await this.trafficSourceRepository.findById(trafficSourceId);

    if (!trafficSource) throw HttpAdapter.notFound("Traffic source not found");
    return trafficSource;
  }

  async assertCanRead(trafficSource: TrafficSource, user: User) {
    if (this.isOwner(trafficSource, user)) return;

    const share =
      await this.sharedTrafficSourceRepository.findByTrafficSourceIdWithSharedWithId(
        trafficSource.id,
        user.id,
      );

    if (share?.status !== "accepted") {
      throw HttpAdapter.forbidden("You don't have access to this traffic source");
    }
  }

  assertCanManage(trafficSource: TrafficSource, user: User) {
    if (this.isOwner(trafficSource, user)) return;

    throw HttpAdapter.forbidden(
      "Read-only access: only the owner can change this traffic source",
    );
  }

  async ensureCanRead(
    trafficSourceId: string,
    user: User,
  ): Promise<TrafficSource> {
    const trafficSource = await this.findOrFail(trafficSourceId);
    await this.assertCanRead(trafficSource, user);
    return trafficSource;
  }

  async ensureCanManage(
    trafficSourceId: string,
    user: User,
  ): Promise<TrafficSource> {
    const trafficSource = await this.findOrFail(trafficSourceId);
    this.assertCanManage(trafficSource, user);
    return trafficSource;
  }
}

export { TrafficSourceAccess };
