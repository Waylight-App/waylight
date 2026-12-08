import { describe, expect, it } from 'vitest';
import { age, type Feed, feedsMeta, groupByCategory, itemMeta, parseRssConfig } from './feed';

describe('rss domain', () => {
  const now = new Date('2026-11-10T12:00:00Z');
  it.each([
    ['2026-11-10T11:55:00Z', '5 min'],
    ['2026-11-10T09:00:00Z', '3 h'],
    ['2026-11-07T12:00:00Z', '3 d'],
  ])('age(%s) = %s', (d, want) => expect(age(new Date(d), now)).toBe(want));
  it('clamps the limit and defaults to unread only', () => {
    expect(parseRssConfig({ limit: 1000 })).toEqual({
      feedId: '',
      unreadOnly: true,
      limit: 100,
      compact: false,
    });
  });

  it('reads the compact option and defaults to off (#125)', () => {
    expect(parseRssConfig({}).compact).toBe(false);
    expect(parseRssConfig({ compact: true }).compact).toBe(true);
    expect(parseRssConfig({ compact: 'yes' }).compact).toBe(false);
  });

  it('builds the meta line with the feed name only for several feeds (#125)', () => {
    const item = { feedTitle: 'Go Blog', publishedAt: new Date('2026-11-10T09:00:00Z') };
    expect(itemMeta(item, false, now)).toBe('Go Blog · 3 h');
    expect(itemMeta(item, true, now)).toBe('3 h');
    expect(itemMeta({ ...item, feedTitle: '' }, false, now)).toBe('3 h');
  });
});

describe('feedsMeta (#905)', () => {
  const feed = (id: string): Feed => ({
    id,
    url: '',
    title: `Feed ${id}`,
    siteUrl: '',
    lastError: '',
    lastFetchedAt: null,
    unread: 0,
    category: '',
  });
  const seven = ['1', '2', '3', '4', '5', '6', '7'].map(feed);

  it('counts every subscribed feed', () => {
    expect(feedsMeta(seven, '')).toBe('7 feeds');
    expect(feedsMeta([feed('1')], '')).toBe('1 feed');
  });
  it('names the chosen feed', () => {
    expect(feedsMeta(seven, '3')).toBe('Feed 3');
  });
  it('says nothing without a feed', () => {
    expect(feedsMeta([], '')).toBeNull();
    expect(feedsMeta(seven, 'gone')).toBeNull();
  });
});

describe('groupByCategory (#97)', () => {
  it('puts uncategorised feeds first and sorts the folders', () => {
    const f = (title: string, category: string) => ({
      id: title,
      url: '',
      title,
      siteUrl: '',
      lastError: '',
      lastFetchedAt: null,
      unread: 0,
      category,
    });
    const groups = groupByCategory([f('a', 'Tech'), f('b', ''), f('c', 'News'), f('d', 'Tech')]);
    expect(groups.map((g) => `${g.category}:${g.feeds.map((x) => x.title).join(',')}`)).toEqual(
      ['_:b', 'News:c', 'Tech:a,d'].map((s) => s.replace('_', '')),
    );
  });
});
