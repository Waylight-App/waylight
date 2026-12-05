import { TonightUseCases } from '../../features/tonight';
import { TonightAgendaApi } from '../../features/tonight/adapter/api/tonightAgendaApi';
import type { Container } from '../container';
import { WeatherTonightSource } from './weatherSource';

const cache = new WeakMap<Container, TonightUseCases>();

/**
 * The card's use cases over the container's features; one instance per
 * container. The local mode of the extension has no server, so no agenda.
 */
export function tonightFor(c: Container): TonightUseCases {
  let uc = cache.get(c);
  if (!uc) {
    const agenda = c.localMode ? undefined : new TonightAgendaApi(c.http);
    uc = new TonightUseCases(new WeatherTonightSource(c.weather), agenda);
    cache.set(c, uc);
  }
  return uc;
}
