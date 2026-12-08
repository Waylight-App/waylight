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
  const plans = {
    calendarMissing: false,
    events: [{ title: 'Dentist', start: new Date(0), end: new Date(0) }],
    todos: [{ title: 'Taxes', due: '2026-12-03' }],
    waste: [{ label: 'Paper', days: ['2026-12-03'] }],
    servicesDown: ['NAS'],
  };
  const agendaSource = (
    p: () => Promise<typeof plans> = () => Promise.resolve(plans),
  ): TonightAgendaSource => ({
    plans: p,
  });

  it('combines every source', async () => {
    const health = {
      pollen: [{ label: 'Birch', level: 'high' as const }],
      pollenIssued: new Date(0),
      uv: null,
      uvIssued: null,
    };
    const uc = new TonightUseCases(source({ health: () => Promise.resolve(health) }), agendaSource());
    expect(await uc.agenda({})).toEqual({
      calendarMissing: false,
      events: [{ title: 'Dentist', start: new Date(0), end: new Date(0) }],
      todos: [{ title: 'Taxes', due: '2026-12-03' }],
      waste: [{ label: 'Paper', days: ['2026-12-03'] }],
      servicesDown: ['NAS'],
      health,
    });
  });

  it('leaves a failing part empty and keeps the others', async () => {
    const uc = new TonightUseCases(
      source({ health: () => Promise.reject(new Error('dwd')) }),
      agendaSource(() => Promise.reject(new Error('offline'))),
    );
    expect(await uc.agenda({})).toEqual(emptyAgenda());
    const healthy = new TonightUseCases(
      source({ health: () => Promise.reject(new Error('dwd')) }),
      agendaSource(),
    );
    expect((await healthy.agenda({})).servicesDown).toEqual(['NAS']);
  });

  it('does not ask for the agenda when the card has it switched off', async () => {
    let asked = 0;
    const uc = new TonightUseCases(
      source({}),
      agendaSource(() => {
        asked++;
        return Promise.resolve(plans);
      }),
    );
    expect((await uc.agenda({ agenda: false })).events).toEqual([]);
    expect(asked).toBe(0);
  });

  it('is empty without an agenda source', async () => {
    expect(await new TonightUseCases(source({})).agenda({})).toEqual(emptyAgenda());
  });
});
