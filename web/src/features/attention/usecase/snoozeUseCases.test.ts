import { describe, expect, it, vi } from 'vitest';
import type { Snooze } from '../domain/snooze';
import { SnoozeUseCases } from './snoozeUseCases';

const snooze: Snooze = {
  entryId: 'compact:services',
  level: 'problem',
  count: 1,
  until: new Date(2026, 11, 14, 6),
};

describe('SnoozeUseCases', () => {
  it('passes the snoozes through to the gateway', async () => {
    const gateway = { list: vi.fn().mockResolvedValue([snooze]), set: vi.fn().mockResolvedValue(undefined) };
    const uc = new SnoozeUseCases(gateway);
    expect(await uc.list()).toEqual([snooze]);
    await uc.set(snooze);
    expect(gateway.set).toHaveBeenCalledWith(snooze);
  });
});
