import { RssApi } from '../../features/rss/adapter/api/rssApi';
import { RssUseCases } from '../../features/rss/usecase/rssUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    rss: RssUseCases;
  }
}

export const service = defineService('rss', (http) => new RssUseCases(new RssApi(http)));
