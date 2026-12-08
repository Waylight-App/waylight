import { PaperlessApi } from '../../features/paperless/adapter/api/paperlessApi';
import { PaperlessUseCases } from '../../features/paperless/usecase/paperlessUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    paperless: PaperlessUseCases;
  }
}

export const service = defineService('paperless', (http) => new PaperlessUseCases(new PaperlessApi(http)));
