import { Request } from "../../../domain/entities/request";
import { UserGatewayDTO } from "../../../domain/gateways/user";
import { RequestRepository } from "../../../domain/repositories/request";
import { MaskSensitiveDataAdapter } from "../../../infra/adapters/maskSensitiveDataAdapter";
import { FileStorageService } from "../../../infra/service/fileStorageService";

type InputProps = {
  headers: string;
  body: string | null;
  queryParams: string;
  createdAt?: Date;
};

class CreateRequestUseCase {
  constructor(
    private requestRepository: RequestRepository,
    private fileStorageService: FileStorageService,
    private userGateway: UserGatewayDTO
  ) {}

  async execute(input: InputProps, token: string) {
    const { body, headers, queryParams } = input;

    const [bodyUrl, user] = await Promise.all([
      this.fileStorageService.insert(body),
      this.userGateway.findUnique(token),
    ]);

    const request = Request.create({
      headers,
      queryParams,
      bodyUrl,
      bodyPreview: body ? MaskSensitiveDataAdapter.mask(body) : null,
      createdAt: input.createdAt,
    });

    await this.requestRepository.createRequest(request);
    return request.toJson(user.utc);
  }
}

export { CreateRequestUseCase };
