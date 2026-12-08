import { DownloadsApi } from '../../features/downloads/adapter/api/downloadsApi';
import { DownloadsUseCases } from '../../features/downloads/usecase/downloadsUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    downloads: DownloadsUseCases;
  }
}

export const service = defineService('downloads', (http) => new DownloadsUseCases(new DownloadsApi(http)));
