import { describe, expect, it } from 'vitest';
import { formatDay, isoDay, todayIso } from './day';

describe('days', () => {
  it('writes the local calendar day', () => {
    expect(isoDay(new Date(2026, 0, 5))).toBe('2026-01-05');
    expect(todayIso(new Date(2026, 0, 5, 23, 30))).toBe('2026-01-05');
  });

  it('shows the day that was written', () => {
    expect(formatDay('2026-01-05', 'en', { day: 'numeric', month: 'short' })).toBe('Jan 5');
  });
});
