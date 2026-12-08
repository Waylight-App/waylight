import { DockerApi } from '../../features/docker/adapter/api/dockerApi';
import { DockerUseCases } from '../../features/docker/usecase/dockerUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    docker: DockerUseCases;
  }
}

export const service = defineService('docker', (http) => new DockerUseCases(new DockerApi(http)));
