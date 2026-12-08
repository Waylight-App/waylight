import { WasteApi } from '../../features/waste/adapter/api/wasteApi';
import { WasteUseCases } from '../../features/waste/usecase/wasteUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    waste: WasteUseCases;
  }
}

export const service = defineService('waste', (http) => new WasteUseCases(new WasteApi(http)));
