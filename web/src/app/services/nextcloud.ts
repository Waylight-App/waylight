import { NextcloudApi } from '../../features/nextcloud/adapter/api/nextcloudApi';
import { NextcloudUseCases } from '../../features/nextcloud/usecase/nextcloudUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    nextcloud: NextcloudUseCases;
  }
}

export const service = defineService('nextcloud', (http) => new NextcloudUseCases(new NextcloudApi(http)));
