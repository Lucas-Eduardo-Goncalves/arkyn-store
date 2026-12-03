import { DeleteSharedTrafficSourceUseCase } from "../../../app/useCases/sharedTrafficSource/deleteSharedTrafficSourceUseCase";
import { AuthMiddleware } from "../../../main/middlewares/authMiddleware";
import { RouteDTO } from "../../../main/types/RouteDTO";
import { ErrorHandlerAdapter } from "../../adapters/errorHandlerAdapter";
import { SchemaValidatorAdapter } from "../../adapters/schemaValidatorAdapter";
import { deleteSharedTrafficSourceSchema } from "../../schemas/internal/sharedTrafficSource";

class DeleteSharedTrafficSourceController {
  constructor(
    private deleteSharedTrafficSourceUseCase: DeleteSharedTrafficSourceUseCase,
  ) {}

  async handle(route: RouteDTO) {
    try {
      const { token } = await AuthMiddleware.authenticate(route);
      const sharedTrafficSourceId = route.request.params?.sharedTrafficSourceId;

      const schemaValidator = new SchemaValidatorAdapter(
        deleteSharedTrafficSourceSchema,
      );
      const validated = schemaValidator.validate({ sharedTrafficSourceId });

      await this.deleteSharedTrafficSourceUseCase.execute(
        validated.sharedTrafficSourceId,
        token,
      );

      return route.response.json({ deleted: true });
    } catch (error) {
      return ErrorHandlerAdapter.handle(error);
    }
  }
}

export { DeleteSharedTrafficSourceController };
