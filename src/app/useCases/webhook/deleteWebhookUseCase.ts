import { TrafficSourceRepository } from "../../../domain/repositories/trafficSource";
import { WebhookRepository } from "../../../domain/repositories/webhook";
import { HttpAdapter } from "../../../infra/adapters/httpAdapter";
import { currentUser, trafficSourceAccess } from "../../../infra/service/trafficSourceAccess";

type InputProps = {
  webhookId: string;
};

class DeleteWebhookUseCase {
  constructor(
    private webhookRepository: WebhookRepository,
    private trafficSourceRepository: TrafficSourceRepository,
  ) {}

  async execute(input: InputProps, token: string) {
    const { webhookId } = input;

    const webhook = await this.webhookRepository.findById(webhookId);

    if (!webhook) {
      throw HttpAdapter.notFound("Webhook not found");
    }

    const trafficSource = await this.trafficSourceRepository.findById(
      webhook.trafficSourceId,
    );

    if (!trafficSource) {
      throw HttpAdapter.notFound("Traffic source not found");
    }

    trafficSourceAccess.assertCanManage(trafficSource, await currentUser(token));

    await this.webhookRepository.deleteWebhook(webhook);

    return;
  }
}

export { DeleteWebhookUseCase };
