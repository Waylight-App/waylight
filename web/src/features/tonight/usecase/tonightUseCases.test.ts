import { describe, expect, it } from 'vitest';
import { emptyAgenda } from '../domain/outlook';
import type { TonightWeather } from '../domain/tonight';
import { type TonightAgendaSource, type TonightSource, TonightUseCases } from './tonightUseCases';

const sunny: TonightWeather = {
  temperature: 9,
  condition: 'Clear',
  icon: 'clear-day',
  place: '',
  timeZone: '',
  hours: [],
  days: [],
};
const warning = { id: 'w', title: 'Frost', validity: '', severity: 'minor' } as const;

const source = (over: Partial<TonightSource>): TonightSource => ({
  weather: () => Promise.resolve(sunny),
  warnings: () => Promise.resolve([warning]),
  ...over,
});

describe('TonightUseCases.snapshot', () => {
  it('combines the weather and the warnings', async () => {
    const s = await new TonightUseCases(source({})).snapshot({});
    expect(s).toEqual({ weather: sunny, warnings: [warning] });
  });

  it('keeps the card usable when the warnings fail', async () => {
    const uc = new TonightUseCases(source({ warnings: () => Promise.reject(new Error('down')) }));
    expect((await uc.snapshot({})).warnings).toEqual([]);
  });

  it('shows no warnings without a location', async () => {
    const s = await new TonightUseCases(source({ weather: () => Promise.resolve(null) })).snapshot({});
    expect(s).toEqual({ weather: null, warnings: [] });
  });

  it('passes a failing forecast on', async () => {
    const uc = new TonightUseCases(source({ weather: () => Promise.reject(new Error('offline')) }));
    await expect(uc.snapshot({})).rejects.toThrow('offline');
  });
});

describe('TonightUseCases.agenda', () => {
  const agendaSource = (over: Partial<TonightAgendaSource>): TonightAgendaSource => ({
    events: () => Promise.resolve([{ title: 'Dentist', start: new Date(0) }]),
    todos: () => Promise.resolve([{ title: 'Taxes', due: '2026-12-03' }]),
    waste: () => Promise.resolve([{ label: 'Paper', days: ['2026-12-03'] }]),
    servicesDown: () => Promise.resolve(['NAS']),
    ...over,
  });

  it('combines every source', async () => {
    const health = {
      pollen: [{ label: 'Birch', level: 'high' as const }],
      pollenIssued: new Date(0),
      uv: null,
      uvIssued: null,
    };
    const uc = new TonightUseCases(source({ health: () => Promise.resolve(health) }), agendaSource({}));
    expect(await uc.agenda({})).toEqual({
      events: [{ title: 'Dentist', start: new Date(0) }],
      todos: [{ title: 'Taxes', due: '2026-12-03' }],
      waste: [{ label: 'Paper', days: ['2026-12-03'] }],
      servicesDown: ['NAS'],
      health,
    });
  });

  it('leaves a failing source empty and keeps the others', async () => {
    const uc = new TonightUseCases(
      source({ health: () => Promise.reject(new Error('dwd')) }),
      agendaSource({ events: () => Promise.reject(new Error('caldav')) }),
    );
    const a = await uc.agenda({});
    expect(a.events).toEqual([]);
    expect(a.health).toEqual(emptyAgenda().health);
    expect(a.servicesDown).toEqual(['NAS']);
  });

  it('is empty without an agenda source', async () => {
    expect(await new TonightUseCases(source({})).agenda({})).toEqual(emptyAgenda());
  });
});
