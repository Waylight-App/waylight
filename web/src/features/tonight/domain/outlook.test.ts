import { describe, expect, it } from 'vitest';
import {
  addDays,
  emptyAgenda,
  MAX_EVENTS_PER_DAY,
  type TonightEvent,
  moonPhase,
  type OutlookLine,
  outlook,
  WAKE_LEAD_MINUTES,
} from './outlook';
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
  snow: false,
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
  timeZone: '',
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
      snow: false,
    });
  });

  it('names the first wet evening hour', () => {
    const w = weather({ hours: hours((d, h) => ({ precipitation: d === 2 && h >= 21 ? 0.4 : 0 })) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'evening')?.rainFrom).toEqual(at(2, 21));
  });

  it('tells snow from rain', () => {
    const w = weather({
      hours: hours((d, h) => (d === 2 && h >= 20 ? { precipitation: 1, snow: true } : {})),
    });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'evening')).toMatchObject({
      rainFrom: at(2, 20),
      snow: true,
    });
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

  it('does not flag icy roads when it only gets cold before the rain', () => {
    const w = weather({
      hours: hours((d, h) =>
        d === 2 && h === 21
          ? { temperature: 1 }
          : d === 3 && h === 7
            ? { precipitation: 1, temperature: 5 }
            : { temperature: 5 },
      ),
    });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')?.ice).toBe(false);
  });

  it('flags icy roads for freezing rain', () => {
    const w = weather({ hours: hours((d, h) => ({ freezing: d === 3 && h === 4 })) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')?.ice).toBe(true);
  });

  it('leaves the morning out when the forecast does not reach it', () => {
    const w = weather({ hours: hours().slice(0, 6) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')).toBeUndefined();
  });

  it('leaves the morning out while the forecast covers only part of it', () => {
    // 24 hours from 19:00 end at 18:00 tomorrow; dropping the last 11 leaves 06:00 and 07:00.
    const w = weather({ hours: hours().slice(0, 13) });
    expect(find(outlook(w, emptyAgenda(), now, cfg), 'morning')).toBeUndefined();
  });

  it('cuts the weather windows in the time zone of the place', () => {
    const w = (timeZone: string) => weather({ timeZone, hours: hours((_, h) => ({ temperature: h })) });
    // 19:30 UTC is 14:30 in New York: the evening there starts at 23:00 UTC.
    expect(find(outlook(w('America/New_York'), emptyAgenda(), now, cfg), 'evening')?.from).toBe(23);
    // 19:30 UTC is 04:30 in Tokyo: the evening there is over.
    expect(find(outlook(w('Asia/Tokyo'), emptyAgenda(), now, cfg), 'evening')).toBeUndefined();
  });

  const event = (title: string, start: Date, minutes = 60): TonightEvent => ({
    title,
    start,
    end: new Date(start.getTime() + minutes * 60_000),
  });
  const allDay = (title: string, from: string, until: string): TonightEvent => ({
    title,
    start: new Date(`${from}T00:00:00Z`),
    end: new Date(`${until}T00:00:00Z`),
    days: { from, until },
  });
  const listed = (lines: OutlookLine[]) =>
    lines.filter((l) => l.kind === 'event').map((l) => [l.event.title, l.tomorrow]);
  const withEvents = (...events: TonightEvent[]) => ({ ...emptyAgenda(), events });

  it('lists the appointments of today and tomorrow, all-day ones first', () => {
    const agenda = withEvents(
      event('Later', at(3, 14)),
      event('Training', at(2, 20)),
      event('Over', at(2, 8)),
      event('Running', at(2, 19), 120),
      allDay('Holiday', '2026-12-02', '2026-12-04'),
      allDay('Fair', '2026-12-03', '2026-12-04'),
      event('Next week', at(9, 10)),
    );
    expect(listed(outlook(null, agenda, now, cfg))).toEqual([
      ['Holiday', false],
      ['Running', false],
      ['Training', false],
      ['Fair', true],
      ['Later', true],
    ]);
  });

  it('counts the appointments of a day that are not listed', () => {
    const agenda = withEvents(...[8, 9, 10, 11, 12].map((h) => event(`At ${h}`, at(3, h))));
    const lines = outlook(null, agenda, now, cfg).filter((l) => l.kind === 'event');
    expect(lines.map((l) => l.more)).toEqual([0, 0, 5 - MAX_EVENTS_PER_DAY]);
  });

  it('keeps a timed appointment visible behind many all-day ones', () => {
    const fairs = ['A', 'B', 'C'].map((n) => allDay(n, '2026-12-03', '2026-12-04'));
    const agenda = withEvents(...fairs, event('Dentist', at(3, 8, 30)));
    const lines = outlook(null, agenda, now, cfg).filter((l) => l.kind === 'event');
    expect(lines.map((l) => l.event.title)).toEqual(['A', 'B', 'Dentist']);
    expect(lines[2]).toMatchObject({ wakeAt: at(3, 7), more: 1 });
  });

  it('suggests a wake-up time before the first timed appointment tomorrow', () => {
    const dentist = event('Dentist', at(3, 8, 30));
    const agenda = withEvents(event('Later', at(3, 14)), dentist, allDay('Fair', '2026-12-03', '2026-12-04'));
    const lines = outlook(null, agenda, now, cfg).filter((l) => l.kind === 'event');
    expect(lines.map((l) => l.wakeAt)).toEqual([
      null,
      new Date(dentist.start.getTime() - WAKE_LEAD_MINUTES * 60_000),
      null,
    ]);
  });

  it('suggests no wake-up time for an appointment in the afternoon or evening', () => {
    const agenda = withEvents(event('Dinner', at(3, 19)));
    expect(find(outlook(null, agenda, now, cfg), 'event')?.wakeAt).toBeNull();
  });

  it('counts appointments before the morning as tonight', () => {
    const agenda = withEvents(event('Night shift', at(3, 0, 15)));
    expect(listed(outlook(null, agenda, now, cfg))).toEqual([['Night shift', false]]);
  });

  it('offers to connect a calendar when none is connected', () => {
    const lines = outlook(null, { ...emptyAgenda(), calendarMissing: true }, now, cfg);
    expect(find(lines, 'connect_calendar')).toBeDefined();
    expect(find(outlook(null, emptyAgenda(), now, cfg), 'connect_calendar')).toBeUndefined();
  });

  it('keeps the coming morning as tomorrow after midnight', () => {
    const late = at(3, 0, 30);
    const agenda = {
      ...emptyAgenda(),
      events: [event('Dentist', at(3, 8, 30))],
      todos: [{ title: 'Taxes', due: '2026-12-03' }],
    };
    const w = weather({ hours: hours((d, h) => ({ temperature: d === 3 && h === 7 ? -2 : 3 })) });
    const lines = outlook(w, agenda, late, cfg);
    expect(find(lines, 'event')).toMatchObject({ tomorrow: true, wakeAt: at(3, 7) });
    expect(find(lines, 'morning')).toMatchObject({ min: -2, frost: true });
    expect(find(lines, 'todos')?.titles).toEqual(['Taxes']);
  });

  it('names the bin collected on the local tomorrow', () => {
    const agenda = {
      ...emptyAgenda(),
      waste: [
        { label: 'Paper', days: ['2026-12-03', '2026-12-17'] },
        { label: 'Residual', days: ['2026-12-04'] },
      ],
    };
    expect(find(outlook(null, agenda, now, cfg), 'waste')?.labels).toEqual(['Paper']);
  });

  it('shows pollen and UV only from a feed issued today', () => {
    const health = {
      pollen: [{ label: 'Birch', level: 'high' as const }],
      pollenIssued: at(2, 10),
      uv: { index: 7, level: 'high' as const },
      uvIssued: at(1, 7),
    };
    const lines = outlook(null, { ...emptyAgenda(), health }, now, cfg);
    expect(find(lines, 'pollen')).toBeDefined();
    expect(find(lines, 'uv')).toBeUndefined();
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
      waste: [{ label: 'Paper', days: ['2026-12-03'] }],
      events: [event('Training', at(2, 20))],
    };
    const kinds = outlook(weather(), agenda, now, cfg).map((l) => l.kind);
    expect(kinds).toEqual(['services', 'evening', 'event', 'morning', 'waste', 'moon']);
  });

  it('uses the configured time zone for today and tomorrow', () => {
    // 21:30 UTC is 06:30 in Tokyo: dinner at 10:00 UTC is tonight there, tomorrow in UTC.
    const agenda = withEvents(event('Dinner', at(3, 10)));
    expect(listed(outlook(null, agenda, at(2, 21, 30), cfg))).toEqual([['Dinner', true]]);
    const tokyo = { ...cfg, timeZone: 'Asia/Tokyo' };
    expect(listed(outlook(null, agenda, at(2, 21, 30), tokyo))).toEqual([['Dinner', false]]);
  });

  it('finds tomorrow on both daylight-saving nights', () => {
    const berlin = { ...cfg, timeZone: 'Europe/Berlin' };
    const sunday = { title: 'Sunday', due: '2026-03-29' };
    // 23:30 on Saturday before the 23-hour day.
    const spring = outlook(
      null,
      { ...emptyAgenda(), todos: [sunday] },
      new Date('2026-03-28T22:30:00Z'),
      berlin,
    );
    expect(find(spring, 'todos')?.titles).toEqual(['Sunday']);
    // 23:30 on Saturday before the 25-hour day.
    const autumn = { title: 'Sunday', due: '2026-10-25' };
    const fall = outlook(
      null,
      { ...emptyAgenda(), todos: [autumn] },
      new Date('2026-10-24T21:30:00Z'),
      berlin,
    );
    expect(find(fall, 'todos')?.titles).toEqual(['Sunday']);
  });
});

describe('addDays', () => {
  it('counts calendar days across month and year ends', () => {
    expect(addDays('2026-12-31', 1)).toBe('2027-01-01');
    expect(addDays('2026-03-01', -1)).toBe('2026-02-28');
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
