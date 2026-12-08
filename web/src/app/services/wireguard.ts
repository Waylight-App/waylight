import { WireGuardApi } from '../../features/wireguard/adapter/api/wireguardApi';
import { WireGuardUseCases } from '../../features/wireguard/usecase/wireguardUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    wireguard: WireGuardUseCases;
  }
}

export const service = defineService('wireguard', (http) => new WireGuardUseCases(new WireGuardApi(http)));
