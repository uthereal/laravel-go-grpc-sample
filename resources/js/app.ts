import Alpine from 'alpinejs';
import { createClient } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { InspireService } from '../../genproto/ts/inspire/inspire_service_pb';

const client = createClient(
  InspireService,
  createConnectTransport({ baseUrl: window.location.origin }),
);

Alpine.data('inspireQuote', () => ({
  quote: '',
  timer: undefined as number | undefined,

  async init() {
    await this.draw();
    this.timer = window.setInterval(() => {
      void this.draw();
    }, 60_000);
  },

  destroy() {
    if (this.timer !== undefined) {
      window.clearInterval(this.timer);
    }
  },

  async draw() {
    const res = await client.drawQuote({});
    this.quote = res.quote;
  },
}));

Alpine.start();
