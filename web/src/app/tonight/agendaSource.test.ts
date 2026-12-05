import { describe, expect, it } from 'vitest';
import type { Container } from '../container';
import { ContainerAgendaSource } from './agendaSource';

/** A container with only what the agenda source reads. */
function container(modules: () => string[]) {
  let loads = 0;
  const c = {
    enabledModules: () => {
      loads++;
      return Promise.resolve({ modules: new Set(modules()), widgetKinds: new Set<string>(), dataKinds: {} });
    },
    waste: {
      upcoming: () =>
        Promise.resolve({ types: [{ label: 'Paper', dates: [new Date(2026, 11, 3)], daysUntil: 1 }] }),
    },
  } as unknown as Container;
  return { c, loads: () => loads };
}

describe('ContainerAgendaSource', () => {
  it('loads the module list again for each poll, since the account may change', async () => {
    let enabled = ['waste'];
    const { c, loads } = container(() => enabled);
    let now = 0;
    const source = new ContainerAgendaSource(c, () => now);
    expect(await source.waste()).toEqual([{ label: 'Paper', days: ['2026-12-03'] }]);
    await source.servicesDown();
    expect(loads()).toBe(1);

    enabled = [];
    now = 10 * 60_000;
    expect(await source.waste()).toEqual([]);
    expect(loads()).toBe(2);
  });
});
