import { PortainerApi } from '../../features/portainer/adapter/api/portainerApi';
import { PortainerUseCases } from '../../features/portainer/usecase/portainerUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    portainer: PortainerUseCases;
  }
}

export const service = defineService('portainer', (http) => new PortainerUseCases(new PortainerApi(http)));
