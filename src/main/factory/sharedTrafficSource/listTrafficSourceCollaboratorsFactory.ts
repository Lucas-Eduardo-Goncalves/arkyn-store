import { ListTrafficSourceCollaboratorsUseCase } from "../../../app/useCases/sharedTrafficSource/listTrafficSourceCollaboratorsUseCase";
import { ListTrafficSourceCollaboratorsController } from "../../../infra/controllers/sharedTrafficSource/listTrafficSourceCollaboratorsController";
import { UserGateway } from "../../../infra/gateways/user";
import { PrismaSharedTrafficSourceRepository } from "../../../infra/repositories/sharedTrafficSource";

const listTrafficSourceCollaboratorsUseCase = new ListTrafficSourceCollaboratorsUseCase(
  new PrismaSharedTrafficSourceRepository(),
  new UserGateway(),
);

const listTrafficSourceCollaboratorsController = new ListTrafficSourceCollaboratorsController(listTrafficSourceCollaboratorsUseCase);

const listTrafficSourceCollaborators = {
  handle: listTrafficSourceCollaboratorsController.handle.bind(listTrafficSourceCollaboratorsController),
};

export { listTrafficSourceCollaborators };
