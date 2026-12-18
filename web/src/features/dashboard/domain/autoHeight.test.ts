import { describe, expect, it } from 'vitest';
import {
  AUTO_ROWS,
  resizeByDrag,
  rowsForHeight,
  setAutoHeight,
  toStoredLayout,
  withAutoRows,
} from './autoHeight';
import type { LayoutItem } from './layout';

const ROW = 56;
const GAP = 16;
const items: LayoutItem[] = [
  { id: 'a', x: 0, y: 0, w: 4, h: 4, autoHeight: true },
  { id: 'b', x: 0, y: 4, w: 4, h: 2 },
];
const byId = (list: LayoutItem[], id: string) => list.find((i) => i.id === id);

describe('rowsForHeight', () => {
  it('rounds up to whole rows within the limits', () => {
    expect(rowsForHeight(200, ROW, GAP)).toBe(3);
    expect(rowsForHeight(201, ROW, GAP)).toBe(4);
    expect(rowsForHeight(10, ROW, GAP)).toBe(AUTO_ROWS.min);
    expect(rowsForHeight(5000, ROW, GAP)).toBe(AUTO_ROWS.max);
  });
});

describe('withAutoRows', () => {
  it('grows a dynamic item and moves the one below', () => {
    const shown = withAutoRows(items, new Map([['a', 400]]), ROW, GAP);
    expect(byId(shown, 'a')?.h).toBe(6);
    expect(byId(shown, 'b')?.y).toBe(6);
  });

  it('shrinks it and leaves the one below where it is', () => {
    const shown = withAutoRows(items, new Map([['a', 100]]), ROW, GAP);
    expect(byId(shown, 'a')?.h).toBe(2);
    expect(byId(shown, 'b')?.y).toBe(4);
  });

  it('leaves other items and unmeasured ones as stored', () => {
    expect(withAutoRows(items, new Map([['b', 600]]), ROW, GAP)).toEqual(items);
    expect(withAutoRows(items, new Map(), ROW, GAP)).toEqual(items);
  });
});

describe('toStoredLayout', () => {
  it('gives dynamic items their stored height without overlaps', () => {
    const shown = withAutoRows(items, new Map([['a', 100]]), ROW, GAP);
    expect(toStoredLayout(shown, items)).toEqual(items);
  });
});

describe('setAutoHeight', () => {
  it('makes the tile freely sized when switched on', () => {
    const sized: LayoutItem[] = [{ id: 'a', x: 0, y: 0, w: 4, h: 4, size: 'medium' }];
    expect(setAutoHeight(sized, 'a', true)).toEqual([{ id: 'a', x: 0, y: 0, w: 4, h: 4, autoHeight: true }]);
  });

  it('reflows around the stored height when switched off', () => {
    const overlapping: LayoutItem[] = [
      { ...items[1], id: 'a', y: 0, h: 4, autoHeight: true } as LayoutItem,
      { id: 'b', x: 0, y: 2, w: 4, h: 2 },
    ];
    const off = setAutoHeight(overlapping, 'a', false);
    expect(byId(off, 'a')).toEqual({ id: 'a', x: 0, y: 0, w: 4, h: 4 });
    expect(byId(off, 'b')?.y).toBe(4);
  });
});

describe('resizeByDrag', () => {
  it('frees a sized tile', () => {
    const sized: LayoutItem[] = [{ id: 'a', x: 0, y: 0, w: 4, h: 4, size: 'medium' }];
    expect(resizeByDrag(sized, 'a', 5, 4)).toEqual([{ id: 'a', x: 0, y: 0, w: 5, h: 4 }]);
  });

  it('shows the compact view on a very small tile', () => {
    const free: LayoutItem[] = [{ id: 'a', x: 0, y: 0, w: 4, h: 4 }];
    expect(resizeByDrag(free, 'a', 3, 2)[0]?.size).toBe('small');
    expect(resizeByDrag(free, 'a', 6, 1)[0]?.size).toBe('strip');
  });

  it('keeps the dynamic height on a width change and ends it on a height change', () => {
    expect(byId(resizeByDrag(items, 'a', 6, 4), 'a')?.autoHeight).toBe(true);
    expect(byId(resizeByDrag(items, 'a', 4, 5), 'a')?.autoHeight).toBeUndefined();
  });

  it('changes nothing without a new size', () => {
    expect(resizeByDrag(items, 'a', 4, 4)).toEqual(items);
  });
});
