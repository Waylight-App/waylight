import { TransferApi } from '../../features/transfer/adapter/api/transferApi';
import { TransferUseCases } from '../../features/transfer/usecase/transferUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    transfer: TransferUseCases;
  }
}

export const service = defineService('transfer', (http) => new TransferUseCases(new TransferApi(http)));
