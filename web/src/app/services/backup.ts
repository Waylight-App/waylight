import { BackupApi } from '../../features/backup/adapter/api/backupApi';
import { BackupUseCases } from '../../features/backup/usecase/backupUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    backup: BackupUseCases;
  }
}

export const service = defineService('backup', (http) => new BackupUseCases(new BackupApi(http)));
