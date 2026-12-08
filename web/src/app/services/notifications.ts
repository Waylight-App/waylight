import { NotificationsApi } from '../../features/notifications/adapter/api/notificationsApi';
import { NotificationsUseCases } from '../../features/notifications/usecase/notificationsUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    notifications: NotificationsUseCases;
  }
}

export const service = defineService(
  'notifications',
  (http) => new NotificationsUseCases(new NotificationsApi(http)),
);
