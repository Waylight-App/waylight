import { describe, expect, it } from 'vitest';
import { isDaylight, sunElevation } from './sun';

const BERLIN = { lat: 52.52, lon: 13.405 };
const TROMSO = { lat: 69.65, lon: 18.96 };
const at = (iso: string) => new Date(iso);

describe('isDaylight', () => {
  it('is day at noon and night at midnight in Berlin', () => {
    expect(isDaylight(at('2026-06-21T10:00:00Z'), BERLIN.lat, BERLIN.lon)).toBe(true);
    expect(isDaylight(at('2026-06-21T23:00:00Z'), BERLIN.lat, BERLIN.lon)).toBe(false);
    expect(isDaylight(at('2026-12-21T11:00:00Z'), BERLIN.lat, BERLIN.lon)).toBe(true);
    expect(isDaylight(at('2026-12-21T17:00:00Z'), BERLIN.lat, BERLIN.lon)).toBe(false);
  });

  it('switches near the real sunset', () => {
    // Berlin, 21 Dec 2026: sunrise about 07:15 UTC, sunset about 15:00 UTC.
    expect(isDaylight(at('2026-12-21T06:45:00Z'), BERLIN.lat, BERLIN.lon)).toBe(false);
    expect(isDaylight(at('2026-12-21T07:45:00Z'), BERLIN.lat, BERLIN.lon)).toBe(true);
    expect(isDaylight(at('2026-12-21T14:30:00Z'), BERLIN.lat, BERLIN.lon)).toBe(true);
    expect(isDaylight(at('2026-12-21T15:30:00Z'), BERLIN.lat, BERLIN.lon)).toBe(false);
  });

  it('knows the polar day and the polar night', () => {
    expect(isDaylight(at('2026-06-21T22:00:00Z'), TROMSO.lat, TROMSO.lon)).toBe(true);
    expect(isDaylight(at('2026-12-21T11:00:00Z'), TROMSO.lat, TROMSO.lon)).toBe(false);
  });

  it('puts the sun on the other side of the world below the horizon', () => {
    expect(sunElevation(at('2026-03-20T12:00:00Z'), 0, 0)).toBeGreaterThan(80);
    expect(sunElevation(at('2026-03-20T12:00:00Z'), 0, 180)).toBeLessThan(-80);
  });
});
