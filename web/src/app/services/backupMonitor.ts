import { BackupMonitorApi } from '../../features/backupmonitor/adapter/api/backupMonitorApi';
import { BackupMonitorUseCases } from '../../features/backupmonitor/usecase/backupMonitorUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    backupMonitor: BackupMonitorUseCases;
  }
}

export const service = defineService(
  'backupMonitor',
  (http) => new BackupMonitorUseCases(new BackupMonitorApi(http)),
);
