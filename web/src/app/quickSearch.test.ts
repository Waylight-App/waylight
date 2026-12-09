import { describe, expect, it } from 'vitest';
import { fold, itemTarget, type QuickItem, score, search } from './quickSearch';

const items: QuickItem[] = [
  {
    kind: 'bookmark',
    id: '1',
    title: 'Go documentation',
    detail: 'https://go.dev/doc',
    keywords: ['golang'],
  },
  { kind: 'service', id: '2', title: 'Nextcloud', detail: 'https://cloud.example' },
  { kind: 'note', id: '3', title: 'Router setup', detail: 'Fritz!Box notes' },
  { kind: 'todo', id: '4', title: 'Büro aufräumen', detail: '' },
  { kind: 'bookmark', id: '5', title: 'Nginx', detail: 'https://nginx.org' },
];

describe('quick search', () => {
  it('ranks title prefixes first and groups by kind', () => {
    const groups = search(items, 'n');
    expect(groups.map((g) => g.kind)).toEqual(['bookmark', 'service', 'note', 'todo']);
    expect(groups[0]?.items[0]?.title).toBe('Nginx');
  });
  it('matches every word, keywords and ignores diacritics', () => {
    const go = items[0] as QuickItem;
    expect(score(go, 'golang doc')).toBeGreaterThan(0);
    expect(score(go, 'golang rust')).toBe(0);
    expect(search(items, 'buro')[0]?.items[0]?.id).toBe('4');
    expect(fold('Ärger')).toBe('arger');
  });
  it('returns nothing for blank queries', () => {
    expect(search(items, '  ')).toEqual([]);
  });

  it('ranks results chosen before higher (#159)', () => {
    const list: QuickItem[] = [
      { kind: 'service', id: 'a', title: 'Plex', detail: '' },
      { kind: 'service', id: 'b', title: 'My Plex mirror', detail: '' },
    ];
    expect(search(list, 'plex')[0]?.items.map((i) => i.id)).toEqual(['a', 'b']);
    const boosted = search(list, 'plex', 5, (it, s) => (itemTarget(it) === 'service:b' ? s * 2 : s));
    expect(boosted[0]?.items.map((i) => i.id)).toEqual(['b', 'a']);
    // A boost never turns a non-match into a result.
    expect(search(list, 'jelly', 5, (_, s) => s + 10)).toEqual([]);
  });

  it('keeps wiki pages, which the wiki already matched, as their own last group (#321)', () => {
    const wiki: QuickItem = {
      kind: 'wiki',
      id: 'w1',
      title: 'VPN setup',
      detail: 'IT · Handbook',
      keywords: ['w remote'],
      url: 'https://w/p',
    };
    const groups = search([...items, wiki], 'w remote');
    expect(groups.map((g) => g.kind)).toEqual(['wiki']);
    expect(search([...items, wiki], 'router').map((g) => g.kind)).toEqual(['note']);
  });
});

describe('pre-ranked results', () => {
  it('keeps the order of the source and every result of it', () => {
    const found = ['g', 'f', 'e', 'd', 'c', 'b', 'a'].map((id) => ({
      kind: 'paperless' as const,
      id,
      title: id,
      detail: '',
      keywords: ['tax'],
    }));
    expect(search(found, 'tax')[0]?.items.map((i) => i.id)).toEqual(['g', 'f', 'e', 'd', 'c', 'b', 'a']);
  });
});
