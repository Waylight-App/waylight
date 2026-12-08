import { TransitApi } from '../../features/transit/adapter/api/transitApi';
import { TransitUseCases } from '../../features/transit/usecase/transitUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    transit: TransitUseCases;
  }
}

export const service = defineService('transit', (http) => new TransitUseCases(new TransitApi(http)));
