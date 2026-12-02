import { describe, expect, it } from 'vitest';
import { emptyAgenda, moonPhase, type OutlookLine, outlook, WAKE_LEAD_MINUTES } from './outlook';
import type { TonightConfig, TonightHour, TonightWeather } from './tonight';

const cfg: TonightConfig = { timeZone: 'UTC', hour12: false };
const at = (day: number, hour: number, minute = 0) => new Date(Date.UTC(2026, 11, day, hour, minute));
const now = at(2, 19, 30);

const hour = (day: number, h: number, over: Partial<TonightHour> = {}): TonightHour => ({
  time: at(day, h),
  temperature: 5,
  precipitationProbability: 0,
  precipitation: 0,
  freezing: false,
  clear: true,
  ...over,
});

/** 24 hours from the current one, each built by `make`. */
const hours = (make: (day: number, h: number) => Partial<TonightHour> = () => ({})): TonightHour[] =>
  Array.from({ length: 24 }, (_, i) => {
    const t = new Date(at(2, 19).getTime() + i * 3600_000);
    return hour(t.getUTCDate(), t.getUTCHours(), make(t.getUTCDate(), t.getUTCHours()));
  });

const weather = (over: Partial<TonightWeather> = {}): TonightWeather => ({
  temperature: 6,
  condition: 'Clear',
  icon: 'clear-night',
  place: '',
  hours: hours(),
  days: [{ date: at(2, 0), icon: '', label: '', max: 8, min: 1, rain: 0, sunset: at(2, 15, 50) }],
  ...over,
});

const find = <K extends OutlookLine['kind']>(lines: OutlookLine[], kind: K) =>
  lines.find((l): l is Extract<OutlookLine, { kind: K }> => l.kind === kind);

describe('outlook', () => {
  it('describes the rest of the evening', () => {
    const w = weather({ hours: hours((d, h) => ({ temperature: d === 2 ? 30 - h : 0 })) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'evening')).toEqual({
      kind: 'evening',
      from: 11,
      to: 7,
      rainFrom: null,
    });
  });

  it('names the first wet evening hour', () => {
    const w = weather({ hours: hours((d, h) => ({ precipitation: d === 2 && h >= 21 ? 0.4 : 0 })) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'evening')?.rainFrom).toEqual(at(2, 21));
  });

  it('flags frost tomorrow morning', () => {
    const w = weather({ hours: hours((d, h) => ({ temperature: d === 3 && h === 7 ? -2 : 3 })) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')).toEqual({
      kind: 'morning',
      min: -2,
      frost: true,
      ice: false,
    });
  });

  it('flags icy roads when overnight rain meets the cold', () => {
    const w = weather({
      hours: hours((d, h) =>
        d === 2 && h === 22 ? { precipitation: 1, temperature: 1 } : { temperature: 2 },
      ),
    });
    const m = find(outlook(w, emptyAgenda(), now, cfg), 'morning');
    expect(m).toMatchObject({ frost: false, ice: true });
  });

  it('flags icy roads for freezing rain', () => {
    const w = weather({ hours: hours((d, h) => ({ freezing: d === 3 && h === 4 })) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')?.ice).toBe(true);
  });

  it('leaves the morning out when the forecast does not reach it', () => {
    const w = weather({ hours: hours().slice(0, 6) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')).toBeUndefined();
  });

  it('shows the sunset only while it is ahead', () => {
    expect(find(outlook(weather(), emptyAgenda(), now, cfg), 'sunset')).toBeUndefined();
    const lines = outlook(weather(), emptyAgenda(), at(2, 14), cfg);
    expect(find(lines, 'sunset')?.at).toEqual(at(2, 15, 50));
  });

  it('notes a clear evening sky with the moon', () => {
    expect(find(outlook(weather(), emptyAgenda(), now, cfg), 'moon')?.clear).toBe(true);
    const cloudy = weather({ hours: hours(() => ({ clear: false })) });
    expect(find(outlook(cloudy, emptyAgenda(), now, cfg), 'moon')?.clear).toBe(false);
  });

  it('lists the appointments still ahead tonight', () => {
    const agenda = {
      ...emptyAgenda(),
      events: [
        { title: 'Call', start: at(2, 21) },
        { title: 'Past', start: at(2, 18) },
        { title: 'Training', start: at(2, 20) },
      ],
    };
    expect(find(outlook(null, agenda, now, cfg), 'events')).toEqual({
      kind: 'events',
      first: { title: 'Training', start: at(2, 20) },
      more: 1,
    });
  });

  it('suggests a wake-up time before the first appointment tomorrow', () => {
    const dentist = { title: 'Dentist', start: at(3, 8, 30) };
    const agenda = { ...emptyAgenda(), events: [{ title: 'Later', start: at(3, 14) }, dentist] };
    expect(find(outlook(null, agenda, now, cfg), 'first_event')).toEqual({
      kind: 'first_event',
      event: dentist,
      wakeAt: new Date(dentist.start.getTime() - WAKE_LEAD_MINUTES * 60_000),
    });
  });

  it('keeps only the to-dos due tomorrow', () => {
    const agenda = {
      ...emptyAgenda(),
      todos: [
        { title: 'Taxes', due: '2026-12-03' },
        { title: 'Today', due: '2026-12-02' },
      ],
    };
    expect(find(outlook(null, agenda, now, cfg), 'todos')?.titles).toEqual(['Taxes']);
  });

  it('puts problems first and the sky last', () => {
    const agenda = {
      ...emptyAgenda(),
      servicesDown: ['NAS'],
      wasteTomorrow: ['Paper'],
      events: [{ title: 'Training', start: at(2, 20) }],
    };
    const kinds = outlook(weather(), agenda, now, cfg).map((l) => l.kind);
    expect(kinds).toEqual(['services', 'evening', 'events', 'morning', 'waste', 'moon']);
  });

  it('uses the configured time zone for today and tomorrow', () => {
    // 23:30 UTC is already the next day in Berlin.
    const late = at(2, 23, 30);
    const agenda = { ...emptyAgenda(), events: [{ title: 'Breakfast', start: at(3, 7) }] };
    expect(find(outlook(null, agenda, late, cfg), 'first_event')).toBeDefined();
    const berlin = { ...cfg, timeZone: 'Europe/Berlin' };
    expect(find(outlook(null, agenda, late, berlin), 'events')?.first.title).toBe('Breakfast');
  });
});

describe('moonPhase', () => {
  it.each([
    ['2026-01-18T19:52:00Z', 'new'],
    ['2026-01-03T10:03:00Z', 'full'],
    ['2026-01-26T04:47:00Z', 'first_quarter'],
    ['2026-01-10T15:48:00Z', 'last_quarter'],
  ])('%s is %s', (iso, phase) => {
    expect(moonPhase(new Date(iso))).toBe(phase);
  });
});
