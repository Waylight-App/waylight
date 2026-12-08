import { SpeedtestApi } from '../../features/speedtest/adapter/api/speedtestApi';
import { SpeedtestUseCases } from '../../features/speedtest/usecase/speedtestUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    speedtest: SpeedtestUseCases;
  }
}

export const service = defineService('speedtest', (http) => new SpeedtestUseCases(new SpeedtestApi(http)));
