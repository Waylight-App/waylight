import { afterEach, describe, expect, it, vi } from 'vitest';
import { applyTheme, resolveTheme, type ThemeMode } from './theme';

describe('resolveTheme', () => {
  it.each([
    ['system', true, 'dark'],
    ['system', false, 'light'],
    ['light', true, 'light'],
    ['dark', false, 'dark'],
  ] as const)('%s with prefersDark=%s -> %s', (mode, prefersDark, want) => {
    expect(resolveTheme(mode, prefersDark)).toBe(want);
  });
});

describe('applyTheme with a sun place (#863)', () => {
  const berlin = { id: 'home', lat: 52.52, lon: 13.405 };
  const dataset: Record<string, string> = {};

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  // The tests run without a DOM, so the two globals applyTheme reads are stubbed.
  function run(mode: ThemeMode, sun: typeof berlin, prefersDark: boolean) {
    const media = { matches: prefersDark, addEventListener() {}, removeEventListener() {} };
    vi.stubGlobal('window', { matchMedia: () => media });
    vi.stubGlobal('document', { documentElement: { dataset } });
    return applyTheme(mode, sun);
  }

  it('follows the sun instead of the system and switches at dusk', () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-12-21T12:00:00Z'));
    const stop = run('system', berlin, true);
    expect(dataset['theme']).toBe('light');
    vi.setSystemTime(new Date('2026-12-21T16:00:00Z'));
    vi.advanceTimersByTime(60_000);
    expect(dataset['theme']).toBe('dark');
    stop();
  });

  it('ignores the place for an explicit choice and without a place', () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-12-21T12:00:00Z'));
    run('dark', berlin, false)();
    expect(dataset['theme']).toBe('dark');
    run('system', { ...berlin, id: '' }, true)();
    expect(dataset['theme']).toBe('dark');
  });
});
