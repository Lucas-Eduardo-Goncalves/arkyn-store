import { TrafficSource } from "../../domain/entities/trafficSource";
import { SharedTrafficSourceRepository } from "../../domain/repositories/sharedTrafficSource";
import { TrafficSourceRepository } from "../../domain/repositories/trafficSource";
import { User } from "../../domain/views/user";
import { HttpAdapter } from "../../infra/adapters/httpAdapter";

// Metrics expose aggregated data, so only the owner, users with an accepted
// share, or admins are allowed to read them.
class TrafficSourceAccess {
  constructor(
    private trafficSourceRepository: TrafficSourceRepository,
    private sharedTrafficSourceRepository: SharedTrafficSourceRepository,
  ) {}

  async ensureCanRead(
    trafficSourceId: string,
    user: User,
  ): Promise<TrafficSource> {
    const trafficSource =
      await this.trafficSourceRepository.findById(trafficSourceId);

    if (!trafficSource) throw HttpAdapter.notFound("Traffic source not found");

    if (trafficSource.userId === user.id) return trafficSource;
    if (user.role === "admin") return trafficSource;

    const share =
      await this.sharedTrafficSourceRepository.findByTrafficSourceIdWithSharedWithId(
        trafficSourceId,
        user.id,
      );

    if (share?.status !== "accepted") {
      throw HttpAdapter.forbidden("You don't have access to this traffic source");
    }

    return trafficSource;
  }
}

export { TrafficSourceAccess };
