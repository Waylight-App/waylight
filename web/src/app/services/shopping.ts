import { ShoppingApi } from '../../features/shopping/adapter/api/shoppingApi';
import { ShoppingUseCases } from '../../features/shopping/usecase/shoppingUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    shopping: ShoppingUseCases;
  }
}

export const service = defineService('shopping', (http) => new ShoppingUseCases(new ShoppingApi(http)));
