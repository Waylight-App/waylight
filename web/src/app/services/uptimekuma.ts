import { UptimeKumaApi } from '../../features/uptimekuma/adapter/api/uptimeKumaApi';
import { UptimeKumaUseCases } from '../../features/uptimekuma/usecase/uptimeKumaUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    uptimekuma: UptimeKumaUseCases;
  }
}

export const service = defineService('uptimekuma', (http) => new UptimeKumaUseCases(new UptimeKumaApi(http)));
