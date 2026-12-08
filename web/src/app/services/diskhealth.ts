import { DiskHealthApi } from '../../features/diskhealth/adapter/api/diskHealthApi';
import { DiskHealthUseCases } from '../../features/diskhealth/usecase/diskHealthUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    diskhealth: DiskHealthUseCases;
  }
}

export const service = defineService('diskhealth', (http) => new DiskHealthUseCases(new DiskHealthApi(http)));
