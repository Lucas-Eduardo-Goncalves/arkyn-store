import { DeleteSharedTrafficSourceUseCase } from "../../../app/useCases/sharedTrafficSource/deleteSharedTrafficSourceUseCase";
import { DeleteSharedTrafficSourceController } from "../../../infra/controllers/sharedTrafficSource/deleteSharedTrafficSourceController";
import { UserGateway } from "../../../infra/gateways/user";
import { PrismaSharedTrafficSourceRepository } from "../../../infra/repositories/sharedTrafficSource";

const deleteSharedTrafficSourceUseCase = new DeleteSharedTrafficSourceUseCase(
  new PrismaSharedTrafficSourceRepository(),
  new UserGateway(),
);

const deleteSharedTrafficSourceController = new DeleteSharedTrafficSourceController(deleteSharedTrafficSourceUseCase);

const deleteSharedTrafficSource = {
  handle: deleteSharedTrafficSourceController.handle.bind(deleteSharedTrafficSourceController),
};

export { deleteSharedTrafficSource };
