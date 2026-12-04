import { ComposeHttpTrafficRecordEvent } from "../../domain/events/composeHttpTrafficRecordEvent";
import { CreateDomainUseCase } from "../useCases/domain/createDomainUseCase";
import { CreateHttpTrafficUseCase } from "../useCases/httpTraffic/createHttpTrafficUseCase";
import { CreatePathnameUseCase } from "../useCases/pathname/createPathnameUseCase";
import { CreateRequestUseCase } from "../useCases/request/createRequestUseCase";
import { CreateResponseUseCase } from "../useCases/response/createResponseUseCase";

const MAX_CLOCK_SKEW_MS = 60_000;

// The log is dated by when it reached the ingest API, not when the worker
// delivered it here. A missing, invalid or future timestamp falls back to now.
function resolveReceivedAt(receivedAt?: string): Date {
  const now = new Date();
  if (!receivedAt) return now;

  const date = new Date(receivedAt);
  if (Number.isNaN(date.getTime())) return now;
  if (date.getTime() > now.getTime() + MAX_CLOCK_SKEW_MS) return now;

  return date;
}

class OnComposeHttpTrafficRecordEvent {
  constructor(
    private createDomainUseCase: CreateDomainUseCase,
    private createPathnameUseCase: CreatePathnameUseCase,
    private createHttpTrafficUseCase: CreateHttpTrafficUseCase,
    private createRequestUseCase: CreateRequestUseCase,
    private createResponseUseCase: CreateResponseUseCase
  ) {}

  async handle(input: ComposeHttpTrafficRecordEvent) {
    const {
      domainUrl,
      pathnameUrl,
      trafficSourceId,
      status,
      protocol,
      method,
      trafficUserId,
      requestHeaders,
      requestBody,
      queryParams,
      responseHeaders,
      responseBody,
      elapsedTime,
      token,
      receivedAt,
    } = input;

    const createdAt = resolveReceivedAt(receivedAt);

    const domain = await this.createDomainUseCase.execute(
      { trafficSourceId, value: domainUrl, protocol },
      token
    );

    const pathname = await this.createPathnameUseCase.execute(
      { trafficSourceId, domainId: domain.id, value: pathnameUrl },
      token
    );

    const [request, response] = await Promise.all([
      this.createRequestUseCase.execute(
        { body: requestBody, headers: requestHeaders, queryParams, createdAt },
        token
      ),
      this.createResponseUseCase.execute(
        { body: responseBody, headers: responseHeaders, createdAt },
        token
      ),
    ]);

    await this.createHttpTrafficUseCase.execute(
      {
        trafficSourceId,
        domainId: domain.id,
        pathnameId: pathname.id,
        status,
        method,
        trafficUserId,
        elapsedTime,
        requestId: request.id,
        responseId: response.id,
        createdAt,
      },
      token
    );
  }
}

export { OnComposeHttpTrafficRecordEvent };
