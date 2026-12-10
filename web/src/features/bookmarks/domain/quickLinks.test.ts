import { describe, expect, it } from 'vitest';
import type { Bookmark } from './bookmark';
import {
  addQuickLink,
  MAX_QUICK_LINKS,
  moveQuickLink,
  parseQuickLinksConfig,
  quickLinks,
  toggleQuickLink,
} from './quickLinks';

const bm = (id: string): Bookmark => ({ id, title: `Title ${id}`, url: `https://${id}.example` }) as Bookmark;
const many = (n: number) => Array.from({ length: n }, (_, i) => bm(`b${i}`));

describe('parseQuickLinksConfig', () => {
  it('keeps strings once and stops at the maximum', () => {
    const ids = [...many(MAX_QUICK_LINKS + 1).map((b) => b.id), 'b0'];
    expect(parseQuickLinksConfig({ ids }).ids).toHaveLength(MAX_QUICK_LINKS);
  });
  it('treats anything unexpected as no choice', () => {
    expect(parseQuickLinksConfig({}).ids).toEqual([]);
    expect(parseQuickLinksConfig({ ids: 'x' }).ids).toEqual([]);
    expect(parseQuickLinksConfig({ ids: [1, 'a', null] }).ids).toEqual(['a']);
  });
});

describe('quickLinks', () => {
  it('fills the widget with the first bookmarks without a choice', () => {
    expect(quickLinks(many(MAX_QUICK_LINKS + 1), { ids: [] })).toHaveLength(MAX_QUICK_LINKS);
  });
  it('shows the chosen bookmarks in order and skips deleted ones', () => {
    expect(quickLinks(many(5), { ids: ['b3', 'gone', 'b1'] }).map((b) => b.id)).toEqual(['b3', 'b1']);
  });
});

describe('toggleQuickLink', () => {
  it('adds and removes', () => {
    expect(toggleQuickLink(['a'], 'b')).toEqual(['a', 'b']);
    expect(toggleQuickLink(['a', 'b'], 'a')).toEqual(['b']);
  });
  it('stops adding at the maximum', () => {
    const full = many(MAX_QUICK_LINKS).map((b) => b.id);
    expect(toggleQuickLink(full, 'extra')).toEqual(full);
  });
});

describe('addQuickLink', () => {
  it('keeps the shown tiles and appends the new link once', () => {
    const [a, b] = many(2) as [Bookmark, Bookmark];
    expect(addQuickLink([a], b.id)).toEqual([a.id, b.id]);
    // A widget without a choice may already show the new bookmark.
    expect(addQuickLink([a, b], b.id)).toEqual([a.id, b.id]);
  });
});

describe('moveQuickLink', () => {
  it('moves one place and stays inside the list', () => {
    expect(moveQuickLink(['a', 'b', 'c'], 'b', -1)).toEqual(['b', 'a', 'c']);
    expect(moveQuickLink(['a', 'b', 'c'], 'b', 1)).toEqual(['a', 'c', 'b']);
    expect(moveQuickLink(['a', 'b'], 'a', -1)).toEqual(['a', 'b']);
    expect(moveQuickLink(['a', 'b'], 'x', 1)).toEqual(['a', 'b']);
  });
});
