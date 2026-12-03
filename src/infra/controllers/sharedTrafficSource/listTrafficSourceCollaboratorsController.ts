import { ListTrafficSourceCollaboratorsUseCase } from "../../../app/useCases/sharedTrafficSource/listTrafficSourceCollaboratorsUseCase";
import { AuthMiddleware } from "../../../main/middlewares/authMiddleware";
import { RouteDTO } from "../../../main/types/RouteDTO";
import { ErrorHandlerAdapter } from "../../adapters/errorHandlerAdapter";
import { SchemaValidatorAdapter } from "../../adapters/schemaValidatorAdapter";
import { listTrafficSourceCollaboratorsSchema } from "../../schemas/internal/sharedTrafficSource";

class ListTrafficSourceCollaboratorsController {
  constructor(
    private listTrafficSourceCollaboratorsUseCase: ListTrafficSourceCollaboratorsUseCase,
  ) {}

  async handle(route: RouteDTO) {
    try {
      const { token } = await AuthMiddleware.authenticate(route);
      const trafficSourceId = route.request.params?.trafficSourceId;

      const schemaValidator = new SchemaValidatorAdapter(
        listTrafficSourceCollaboratorsSchema,
      );
      const validated = schemaValidator.validate({ trafficSourceId });

      const collaborators =
        await this.listTrafficSourceCollaboratorsUseCase.execute(
          validated.trafficSourceId,
          token,
        );

      return route.response.json(collaborators);
    } catch (error) {
      return ErrorHandlerAdapter.handle(error);
    }
  }
}

export { ListTrafficSourceCollaboratorsController };
