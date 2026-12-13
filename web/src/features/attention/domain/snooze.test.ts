import { describe, expect, it } from 'vitest';
import { nextMorning, snoozeUntilMorning } from './snooze';

describe('snooze (#1104)', () => {
  it('ends at six the next morning, local time', () => {
    expect(nextMorning(new Date(2026, 11, 13, 20, 30))).toEqual(new Date(2026, 11, 14, 6, 0));
    expect(nextMorning(new Date(2026, 11, 13, 23, 59))).toEqual(new Date(2026, 11, 14, 6, 0));
  });

  it('ends this morning when it has not come yet', () => {
    expect(nextMorning(new Date(2026, 11, 13, 4, 0))).toEqual(new Date(2026, 11, 13, 6, 0));
    expect(nextMorning(new Date(2026, 11, 13, 6, 0))).toEqual(new Date(2026, 11, 14, 6, 0));
  });

  it('remembers how bad the entry was', () => {
    const now = new Date(2026, 11, 13, 20, 0);
    expect(snoozeUntilMorning({ id: 'compact:services', level: 'problem', count: 2 }, now)).toEqual({
      entryId: 'compact:services',
      level: 'problem',
      count: 2,
      until: new Date(2026, 11, 14, 6, 0),
    });
    expect(snoozeUntilMorning({ id: 'attention:1', level: 'problem' }, now).count).toBe(0);
  });
});
