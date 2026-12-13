import { describe, expect, it, vi } from 'vitest';
import { SnoozeUseCases } from '../usecase/snoozeUseCases';
import { SnoozeState } from './snoozeState.svelte';

const entry = { id: 'compact:services', level: 'problem' as const, count: 1 };
const evening = new Date(2026, 11, 13, 20, 0);

describe('SnoozeState (#1104)', () => {
  it('hides an entry at once and sends the snooze to the server', async () => {
    const set = vi.fn().mockResolvedValue(undefined);
    const state = new SnoozeState();
    state.attach(new SnoozeUseCases({ list: vi.fn(), set }));
    await state.snooze(entry, evening);
    expect(state.items).toEqual([
      { entryId: 'compact:services', level: 'problem', count: 1, until: new Date(2026, 11, 14, 6, 0) },
    ]);
    expect(set).toHaveBeenCalledWith(state.items[0]);
  });

  it('takes the snooze back when the server refuses it', async () => {
    const set = vi.fn().mockRejectedValue(new Error('Too many entries are snoozed.'));
    const state = new SnoozeState();
    state.attach(new SnoozeUseCases({ list: vi.fn(), set }));
    await state.snooze(entry, evening);
    expect(state.items).toEqual([]);
    expect(state.error).toBe('Too many entries are snoozed.');
  });

  it('replaces an earlier snooze of the same entry', async () => {
    const state = new SnoozeState();
    state.attach(new SnoozeUseCases({ list: vi.fn(), set: vi.fn().mockResolvedValue(undefined) }));
    await state.snooze(entry, evening);
    await state.snooze({ ...entry, count: 2 }, evening);
    expect(state.items.map((s) => s.count)).toEqual([2]);
  });

  it('loads the snoozes and keeps the old ones when loading fails', async () => {
    const snooze = { entryId: 'e', level: 'problem' as const, count: 0, until: new Date(2026, 11, 14, 6) };
    const list = vi.fn().mockResolvedValueOnce([snooze]).mockRejectedValueOnce(new Error('offline'));
    const state = new SnoozeState();
    state.attach(new SnoozeUseCases({ list, set: vi.fn() }));
    await state.refresh();
    await state.refresh();
    expect(state.items).toEqual([snooze]);
    expect(state.error).toBe('offline');
  });

  it('does nothing while detached', async () => {
    const state = new SnoozeState();
    await state.snooze(entry, evening);
    await state.refresh();
    expect(state.items).toEqual([]);
  });
});
