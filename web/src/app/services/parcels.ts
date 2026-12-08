import { ParcelsApi } from '../../features/parcels/adapter/api/parcelsApi';
import { ParcelsUseCases } from '../../features/parcels/usecase/parcelsUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    parcels: ParcelsUseCases;
  }
}

export const service = defineService('parcels', (http) => new ParcelsUseCases(new ParcelsApi(http)));
