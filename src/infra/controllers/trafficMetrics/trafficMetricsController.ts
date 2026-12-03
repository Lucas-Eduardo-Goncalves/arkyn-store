import { z, ZodType } from "zod";

import { SearchParamsMapper } from "../../../app/shared/searchParamsMapper";
import { AuthMiddleware } from "../../../main/middlewares/authMiddleware";
import { RouteDTO } from "../../../main/types/RouteDTO";
import { ErrorHandlerAdapter } from "../../adapters/errorHandlerAdapter";
import { SchemaValidatorAdapter } from "../../adapters/schemaValidatorAdapter";

type MetricsUseCase<Input> = {
  execute: (input: Input, token: string) => Promise<unknown>;
};

// Every metrics route has the same shape: authenticate, validate params +
// query against a schema and return the use case result as JSON.
class TrafficMetricsController<Schema extends ZodType> {
  constructor(
    private useCase: MetricsUseCase<z.infer<Schema>>,
    private schema: Schema,
  ) {}

  async handle(route: RouteDTO) {
    try {
      const { token } = await AuthMiddleware.authenticate(route);

      const searchParams = SearchParamsMapper.toObject({
        query: route.request.query,
        params: route.request.params,
      });

      const schemaValidator = new SchemaValidatorAdapter(this.schema);
      const validatedParams = schemaValidator.validate(searchParams);

      const metrics = await this.useCase.execute(validatedParams, token);

      return route.response.json(metrics);
    } catch (error) {
      return ErrorHandlerAdapter.handle(error);
    }
  }
}

export { TrafficMetricsController };
