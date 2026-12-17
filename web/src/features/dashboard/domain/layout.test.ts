import { describe, expect, it } from 'vitest';
import {
  clampRect,
  collides,
  describeKeyboardStep,
  describeRect,
  findFreeSpot,
  keyboardStep,
  layoutCells,
  moveItem,
  pushDown,
  resizeItem,
  sameLayout,
  setItemSize,
  type LayoutItem,
} from './layout';

const item = (id: string, x: number, y: number, w: number, h: number): LayoutItem => ({ id, x, y, w, h });
const noOverlaps = (items: LayoutItem[]) =>
  items.every((a, i) => items.every((b, j) => i === j || !collides(a, b)));

describe('collides', () => {
  it('detects overlap but not adjacency', () => {
    expect(collides(item('a', 0, 0, 2, 2), item('b', 1, 1, 2, 2))).toBe(true);
    expect(collides(item('a', 0, 0, 2, 2), item('b', 2, 0, 2, 2))).toBe(false);
    expect(collides(item('a', 0, 0, 2, 2), item('b', 0, 2, 2, 2))).toBe(false);
  });
});

describe('clampRect', () => {
  it('keeps rectangles inside the grid', () => {
    expect(clampRect({ x: 11, y: -3, w: 4, h: 0 })).toEqual({ x: 8, y: 0, w: 4, h: 1 });
    expect(clampRect({ x: 0, y: 0, w: 20, h: 99 })).toEqual({ x: 0, y: 0, w: 12, h: 24 });
  });
});

describe('pushDown', () => {
  it('keeps items that overlap nothing where they are', () => {
    const out = pushDown([item('a', 0, 5, 4, 2), item('b', 0, 9, 4, 2), item('c', 4, 3, 4, 1)]);
    expect(out.find((i) => i.id === 'a')).toMatchObject({ y: 5 });
    expect(out.find((i) => i.id === 'b')).toMatchObject({ y: 9 });
    expect(out.find((i) => i.id === 'c')).toMatchObject({ y: 3 });
  });
  it('keeps the pinned item in place and pushes the others below it', () => {
    const out = pushDown([item('a', 0, 0, 4, 2), item('p', 0, 1, 4, 2)], 'p');
    expect(out.find((i) => i.id === 'p')).toMatchObject({ y: 1 });
    expect(out.find((i) => i.id === 'a')).toMatchObject({ y: 3 });
    expect(noOverlaps(out)).toBe(true);
  });
});

describe('moveItem', () => {
  it('pushes the overlapped item down when dropped on another', () => {
    const items = [item('a', 0, 0, 6, 2), item('b', 0, 2, 6, 2)];
    const out = moveItem(items, 'b', 0, 0);
    expect(out.find((i) => i.id === 'b')).toMatchObject({ y: 0 });
    expect(out.find((i) => i.id === 'a')).toMatchObject({ y: 2 });
  });
  it('keeps an item where it is dropped, below a gap', () => {
    const out = moveItem([item('a', 0, 0, 4, 2), item('b', 6, 0, 4, 2)], 'b', 6, 5);
    expect(out.find((i) => i.id === 'b')).toMatchObject({ x: 6, y: 5 });
    expect(out.find((i) => i.id === 'a')).toMatchObject({ x: 0, y: 0 });
  });
  it('moves an item to a free column', () => {
    const out = moveItem([item('a', 0, 0, 4, 2), item('b', 0, 2, 4, 2)], 'b', 6, 0);
    expect(out.find((i) => i.id === 'b')).toMatchObject({ x: 6, y: 0 });
    expect(noOverlaps(out)).toBe(true);
  });
  it('clamps targets outside the grid', () => {
    const out = moveItem([item('a', 0, 0, 4, 2)], 'a', 20, -5);
    expect(out[0]).toMatchObject({ x: 8, y: 0 });
  });
});

describe('resizeItem', () => {
  it('pushes items below when growing', () => {
    const out = resizeItem([item('a', 0, 0, 4, 2), item('b', 0, 2, 4, 2)], 'a', 4, 5);
    expect(out.find((i) => i.id === 'b')).toMatchObject({ y: 5 });
    expect(noOverlaps(out)).toBe(true);
  });
});

describe('findFreeSpot', () => {
  it('fills gaps before adding rows', () => {
    expect(findFreeSpot([item('a', 0, 0, 6, 2)], 6, 2)).toEqual({ x: 6, y: 0, w: 6, h: 2 });
    expect(findFreeSpot([item('a', 0, 0, 12, 2)], 3, 3)).toEqual({ x: 0, y: 2, w: 3, h: 3 });
  });
});

describe('sameLayout', () => {
  it('compares by id and rectangle', () => {
    const a = [item('a', 0, 0, 1, 1), item('b', 1, 0, 1, 1)];
    expect(sameLayout(a, [...a].reverse())).toBe(true);
    expect(sameLayout(a, [item('a', 0, 1, 1, 1), item('b', 1, 0, 1, 1)])).toBe(false);
  });

  describe('keyboardStep', () => {
    const items = [
      { id: 'a', x: 0, y: 0, w: 4, h: 2 },
      { id: 'b', x: 0, y: 2, w: 4, h: 2 },
    ];
    it('moves right and stops at the edge', () => {
      expect(keyboardStep(items, 'a', 'ArrowRight', false)?.find((i) => i.id === 'a')?.x).toBe(1);
      const edge = [{ id: 'a', x: 8, y: 0, w: 4, h: 2 }];
      expect(keyboardStep(edge, 'a', 'ArrowRight', false)).toBeNull();
    });
    it('moves down one row and pushes the widget below', () => {
      const next = keyboardStep(items, 'a', 'ArrowDown', false);
      expect(next?.find((i) => i.id === 'a')?.y).toBe(1);
      expect(next?.find((i) => i.id === 'b')?.y).toBe(3);
    });
    it('resizes with shift', () => {
      expect(keyboardStep(items, 'a', 'ArrowRight', true)?.find((i) => i.id === 'a')?.w).toBe(5);
      expect(keyboardStep([{ id: 'a', x: 0, y: 0, w: 1, h: 1 }], 'a', 'ArrowLeft', true)).toBeNull();
    });
    it('describes positions', () => {
      expect(describeRect({ x: 0, y: 2, w: 4, h: 3 })).toBe('column 1, row 3, 4 × 3 cells');
    });
    it('describes the result of a keyboard step (#257)', () => {
      const r = { x: 4, y: 1, w: 4, h: 3 };
      expect(describeKeyboardStep('Weather', r, false, true)).toBe(
        'Weather moved: column 5, row 2, 4 × 3 cells',
      );
      expect(describeKeyboardStep('Weather', r, true, true)).toBe(
        'Weather resized: column 5, row 2, 4 × 3 cells',
      );
      expect(describeKeyboardStep('Weather', r, false, false)).toBe(
        'Weather cannot move further: column 5, row 2, 4 × 3 cells',
      );
      expect(describeKeyboardStep('Weather', r, true, false)).toBe(
        'Weather cannot grow or shrink further: column 5, row 2, 4 × 3 cells',
      );
    });
  });
});

describe('sized tiles (#595)', () => {
  it('gives an item the cells of a size and leaves the others in place', () => {
    const items = [item('a', 0, 0, 4, 4), item('b', 0, 4, 4, 2)];
    const next = setItemSize(items, 'a', 'small');
    expect(next.find((i) => i.id === 'a')).toEqual({ id: 'a', x: 0, y: 0, w: 3, h: 2, size: 'small' });
    expect(next.find((i) => i.id === 'b')?.y).toBe(4);
    expect(noOverlaps(next)).toBe(true);
  });

  it('makes a tile free again without moving it', () => {
    const next = setItemSize([{ ...item('a', 1, 1, 3, 2), size: 'small' }], 'a', undefined);
    expect(next).toEqual([item('a', 1, 1, 3, 2)]);
  });

  it('counts a size change as a layout change', () => {
    expect(sameLayout([item('a', 0, 0, 3, 2)], [{ ...item('a', 0, 0, 3, 2), size: 'small' }])).toBe(false);
  });

  it('walks through the sizes with Shift + arrow keys', () => {
    const items = [{ ...item('a', 0, 0, 3, 2), size: 'small' as const }];
    expect(keyboardStep(items, 'a', 'ArrowRight', true)?.[0]).toMatchObject({ size: 'medium', w: 4, h: 4 });
    expect(keyboardStep(items, 'a', 'ArrowLeft', true)?.[0]).toMatchObject({ size: 'strip', w: 6, h: 1 });
    const large = [{ ...item('a', 0, 0, 6, 6), size: 'large' as const }];
    expect(keyboardStep(large, 'a', 'ArrowDown', true)).toBeNull();
  });

  it('keeps sizes in layoutCells and drops widget data', () => {
    const widget = { ...item('a', 0, 0, 3, 2), size: 'small' as const, kind: 'todos' };
    expect(layoutCells([widget])).toEqual([{ id: 'a', x: 0, y: 0, w: 3, h: 2, size: 'small' }]);
  });
});
