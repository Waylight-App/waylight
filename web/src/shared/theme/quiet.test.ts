import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { applyQuietMode, isQuietNow, minutesOfDay, type QuietHours } from './quiet';

const night: QuietHours = { enabled: true, start: '22:00', end: '07:00' };
const at = (clock: string) => new Date(`2026-01-15T${clock}:00`);

describe('minutesOfDay', () => {
  it('reads HH:MM and rejects the rest', () => {
    expect(minutesOfDay('00:00')).toBe(0);
    expect(minutesOfDay('07:30')).toBe(450);
    expect(minutesOfDay('23:59')).toBe(1439);
    for (const bad of ['', '24:00', '7:00', '12:60', 'noon']) expect(minutesOfDay(bad)).toBeUndefined();
  });
});

describe('isQuietNow (#1106)', () => {
  it('wraps past midnight', () => {
    expect(isQuietNow(night, at('22:00'))).toBe(true);
    expect(isQuietNow(night, at('23:59'))).toBe(true);
    expect(isQuietNow(night, at('00:00'))).toBe(true);
    expect(isQuietNow(night, at('06:59'))).toBe(true);
  });
  it('excludes the end and the day', () => {
    expect(isQuietNow(night, at('07:00'))).toBe(false);
    expect(isQuietNow(night, at('12:00'))).toBe(false);
    expect(isQuietNow(night, at('21:59'))).toBe(false);
  });
  it('handles a window inside one day', () => {
    const nap: QuietHours = { enabled: true, start: '13:00', end: '15:00' };
    expect(isQuietNow(nap, at('13:00'))).toBe(true);
    expect(isQuietNow(nap, at('14:59'))).toBe(true);
    expect(isQuietNow(nap, at('15:00'))).toBe(false);
    expect(isQuietNow(nap, at('02:00'))).toBe(false);
  });
  it('is never active when off, unset, equal or invalid', () => {
    expect(isQuietNow({ ...night, enabled: false }, at('23:00'))).toBe(false);
    expect(isQuietNow(undefined, at('23:00'))).toBe(false);
    expect(isQuietNow({ enabled: true, start: '08:00', end: '08:00' }, at('08:00'))).toBe(false);
    expect(isQuietNow({ enabled: true, start: 'x', end: '07:00' }, at('23:00'))).toBe(false);
  });
});

describe('applyQuietMode', () => {
  // The tests run without a DOM, so the root element is stubbed.
  const attributes = new Set<string>();
  const hasQuiet = () => attributes.has('data-quiet');

  beforeEach(() => {
    attributes.clear();
    vi.stubGlobal('document', {
      documentElement: {
        setAttribute: (name: string) => attributes.add(name),
        removeAttribute: (name: string) => attributes.delete(name),
      },
    });
  });
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it('sets the attribute inside the window, follows the clock and cleans up', () => {
    vi.useFakeTimers();
    vi.setSystemTime(at('06:59'));
    const stop = applyQuietMode(night);
    expect(hasQuiet()).toBe(true);
    vi.setSystemTime(at('07:00'));
    vi.advanceTimersByTime(60_000);
    expect(hasQuiet()).toBe(false);
    vi.setSystemTime(at('22:00'));
    vi.advanceTimersByTime(60_000);
    expect(hasQuiet()).toBe(true);
    stop();
    expect(hasQuiet()).toBe(false);
  });

  it('stays off when the mode is switched off', () => {
    vi.setSystemTime(at('23:00'));
    applyQuietMode({ ...night, enabled: false })();
    expect(hasQuiet()).toBe(false);
  });
});
