import { TimelineApi } from '../../features/timeline/adapter/api/timelineApi';
import { TimelineUseCases } from '../../features/timeline/usecase/timelineUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    timeline: TimelineUseCases;
  }
}

export const service = defineService('timeline', (http) => new TimelineUseCases(new TimelineApi(http)));
