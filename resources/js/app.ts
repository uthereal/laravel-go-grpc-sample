import Alpine from 'alpinejs';

import { InspireService } from '../../genproto/ts/inspire/inspire_service_pb';
import { createServiceClient } from './client';

const inspireClient = createServiceClient(InspireService);

interface InspireLotteryState {
  quote: string;
  author: string;
  loading: boolean;
  error: string;
  draws: number;
  init(): Promise<void>;
  draw(): Promise<void>;
}

Alpine.data(
  'inspireLottery',
  (): InspireLotteryState => ({
    quote: '',
    author: '',
    loading: false,
    error: '',
    draws: 0,

    async init(): Promise<void> {
      await this.draw();
    },

    async draw(): Promise<void> {
      this.loading = true;
      this.error = '';
      try {
        const res = await inspireClient.drawQuote({});
        this.quote = res.quote;
        this.author = res.author;
        this.draws += 1;
      } catch (err) {
        this.error =
          err instanceof Error ? err.message : 'Failed to draw quote';
      } finally {
        this.loading = false;
      }
    },
  }),
);

Alpine.start();
