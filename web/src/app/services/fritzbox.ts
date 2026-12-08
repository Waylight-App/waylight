import { FritzBoxApi } from '../../features/fritzbox/adapter/api/fritzboxApi';
import { FritzBoxUseCases } from '../../features/fritzbox/usecase/fritzboxUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    fritzbox: FritzBoxUseCases;
  }
}

export const service = defineService('fritzbox', (http) => new FritzBoxUseCases(new FritzBoxApi(http)));
