import { TrueNasApi } from '../../features/truenas/adapter/api/trueNasApi';
import { TrueNasUseCases } from '../../features/truenas/usecase/trueNasUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    truenas: TrueNasUseCases;
  }
}

export const service = defineService('truenas', (http) => new TrueNasUseCases(new TrueNasApi(http)));
