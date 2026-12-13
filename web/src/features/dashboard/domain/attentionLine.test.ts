import { describe, expect, it } from 'vitest';
import {
  type AttentionEntry,
  byUrgency,
  type ListedProblem,
  listedEntries,
  sourceEntry,
  unsnoozed,
  uniqueSources,
} from './attentionLine';

const source = { widgetId: 'w1', module: 'services', title: 'Services' };

describe('attention line (#593)', () => {
  it('lifts only amber and red states into the line', () => {
    expect(sourceEntry(source, { level: 'ok', text: '12 of 12 running' })).toBeNull();
    expect(sourceEntry(source, { level: 'none', text: 'No services yet' })).toBeNull();
    expect(sourceEntry(source, { level: 'problem', text: '11 of 12 running · Nextcloud is down' })).toEqual({
      id: 'compact:services',
      level: 'problem',
      title: 'Services',
      text: '11 of 12 running · Nextcloud is down',
      widgetId: 'w1',
    });
  });

  it('carries the time a failing source was last fine (#1105)', () => {
    const entry = sourceEntry(source, {
      level: 'problem',
      text: 'Nextcloud is down',
      lastOkAt: '2026-12-13T11:56:00Z',
    });
    expect(entry?.lastOkAt).toEqual(new Date('2026-12-13T11:56:00Z'));
    expect(sourceEntry(source, { level: 'problem', text: 'Nextcloud is down' })).not.toHaveProperty(
      'lastOkAt',
    );
  });

  it('puts problems first and keeps the tab order within a level', () => {
    const e = (id: string, level: 'attention' | 'problem') => ({ id, level, title: id, text: '' });
    const ordered = byUrgency([
      e('a', 'attention'),
      e('b', 'problem'),
      e('c', 'attention'),
      e('d', 'problem'),
    ]);
    expect(ordered.map((x) => x.id)).toEqual(['b', 'd', 'a', 'c']);
  });

  it('takes failing connections of this tab or of no tab, not missing setup', () => {
    const items: ListedProblem[] = [
      { id: '1', kind: 'connection', title: 'Immich', text: 'Sign in again', widgetId: 'w9', tabId: 't1' },
      { id: '2', kind: 'connection', title: 'Mail', text: 'No answer', tabId: 't2' },
      { id: '3', kind: 'setup', title: 'Weather', text: 'Choose a place', tabId: 't1' },
      { id: '4', kind: 'connection', title: 'Calendar', text: 'Password refused' },
    ];
    expect(listedEntries(items, 't1')).toEqual([
      { id: 'attention:1', level: 'problem', title: 'Immich', text: 'Sign in again', widgetId: 'w9' },
      { id: 'attention:4', level: 'problem', title: 'Calendar', text: 'Password refused' },
    ]);
  });

  it('keeps one source per module', () => {
    const overview = { widgetId: 'w2', module: 'services', title: 'Status overview' };
    const backup = { widgetId: 'w3', module: 'backupmonitor', title: 'Backups' };
    expect(uniqueSources([source, overview, backup])).toEqual([source, backup]);
  });
});

describe('snoozed entries (#1104)', () => {
  const now = new Date(2026, 11, 13, 20, 0);
  const until = new Date(2026, 11, 14, 6, 0);
  const entry = (over: Partial<AttentionEntry> = {}): AttentionEntry => ({
    id: 'compact:services',
    level: 'problem',
    title: 'Services',
    text: 'Nextcloud is down',
    count: 1,
    ...over,
  });
  const snooze = { entryId: 'compact:services', level: 'problem', count: 1, until };

  it('keeps the count of a status widget on its entry', () => {
    const src = { widgetId: 'w1', module: 'services', title: 'Services' };
    expect(sourceEntry(src, { level: 'problem', text: 'x', count: 2 })?.count).toBe(2);
    expect(sourceEntry(src, { level: 'problem', text: 'x' })).not.toHaveProperty('count');
  });

  it('hides a snoozed entry until the snooze ends', () => {
    expect(unsnoozed([entry()], [snooze], now)).toEqual([]);
    expect(unsnoozed([entry()], [snooze], until)).toHaveLength(1);
  });

  it('shows other entries and entries without a snooze', () => {
    const other = entry({ id: 'attention:1' });
    expect(unsnoozed([entry(), other], [snooze], now)).toEqual([other]);
    expect(unsnoozed([entry()], [], now)).toHaveLength(1);
  });

  it('shows a snoozed entry again when a second service fails', () => {
    expect(unsnoozed([entry({ count: 2 })], [snooze], now)).toHaveLength(1);
  });

  it('shows a snoozed entry again when it turns from amber to red', () => {
    const amber = { ...snooze, level: 'attention' };
    expect(unsnoozed([entry({ level: 'attention' })], [amber], now)).toEqual([]);
    expect(unsnoozed([entry({ level: 'problem' })], [amber], now)).toHaveLength(1);
  });

  it('keeps an entry hidden when it gets better', () => {
    expect(unsnoozed([entry({ level: 'attention', count: 0 })], [snooze], now)).toEqual([]);
  });

  it('does not count a source without a count as worse', () => {
    const e = entry();
    delete e.count;
    expect(unsnoozed([e], [{ ...snooze, count: 0 }], now)).toEqual([]);
  });
});
