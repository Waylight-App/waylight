import { TodoSourcesApi } from '../../features/todos/adapter/api/todosApi';
import { TodoSourcesUseCases } from '../../features/todos/usecase/todosUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    todoSources: TodoSourcesUseCases;
  }
}

export const service = defineService(
  'todoSources',
  (http) => new TodoSourcesUseCases(new TodoSourcesApi(http)),
);
