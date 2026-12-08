import { AdGuardApi } from '../../features/adguard/adapter/api/adguardApi';
import { AdGuardUseCases } from '../../features/adguard/usecase/adguardUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    adguard: AdGuardUseCases;
  }
}

export const service = defineService('adguard', (http) => new AdGuardUseCases(new AdGuardApi(http)));
