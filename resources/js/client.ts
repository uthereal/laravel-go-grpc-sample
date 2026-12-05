import type { DescService } from '@bufbuild/protobuf';
import {
  createClient,
  type Client,
  type Interceptor,
} from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';

/**
 * Creates a type-safe ConnectRPC client configured for browser environments.
 */
export function createServiceClient<T extends DescService>(
  service: T,
  baseUrl = '',
  customInterceptors?: Interceptor[],
): Client<T> {
  const origin =
    typeof window !== 'undefined' &&
    window.location?.origin &&
    window.location.origin !== 'null'
      ? window.location.origin
      : 'http://127.0.0.1:8000';

  const resolvedBaseUrl = baseUrl.startsWith('http')
    ? baseUrl
    : `${origin}${baseUrl}`;

  const transport = createConnectTransport({
    baseUrl: resolvedBaseUrl,
    interceptors: customInterceptors ?? [],
  });

  return createClient(service, transport);
}
