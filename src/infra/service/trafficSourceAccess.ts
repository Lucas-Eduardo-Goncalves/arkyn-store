import { TrafficSourceAccess } from "../../app/services/trafficSourceAccess";
import { UserGateway } from "../gateways/user";
import { PrismaSharedTrafficSourceRepository } from "../repositories/sharedTrafficSource";
import { PrismaTrafficSourceRepository } from "../repositories/trafficSource";

// Shared instance used by every use case that reads or changes data of a
// traffic source.
const trafficSourceAccess = new TrafficSourceAccess(
  new PrismaTrafficSourceRepository(),
  new PrismaSharedTrafficSourceRepository(),
);

const userGateway = new UserGateway();

// The user behind a bearer token (for use cases that only receive the token).
function currentUser(token: string) {
  return userGateway.findUnique(token);
}

export { currentUser, trafficSourceAccess };
