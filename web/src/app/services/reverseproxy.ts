import { ReverseProxyApi } from '../../features/reverseproxy/adapter/api/reverseProxyApi';
import { ReverseProxyUseCases } from '../../features/reverseproxy/usecase/reverseProxyUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    reverseproxy: ReverseProxyUseCases;
  }
}

export const service = defineService(
  'reverseproxy',
  (http) => new ReverseProxyUseCases(new ReverseProxyApi(http)),
);
