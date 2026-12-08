import { SystemApi } from '../../features/system/adapter/api/systemApi';
import { SystemUseCases } from '../../features/system/usecase/systemUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    system: SystemUseCases;
  }
}

export const service = defineService('system', (http) => new SystemUseCases(new SystemApi(http)));
