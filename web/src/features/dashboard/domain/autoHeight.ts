/**
 * Dynamic height (#1047): a widget with autoHeight is shown with as many rows
 * as its content needs. The stored height stays as it was, so switching the
 * option off brings it back; only the view and the gestures work with the
 * measured rows.
 */
import { pushDown, type LayoutItem, resizeItem } from './layout';
import { sizeRect } from './sizes';

/** The smallest and largest number of rows a dynamic widget takes; beyond the maximum it scrolls. */
export const AUTO_ROWS = { min: 2, max: 8 } as const;

/** Rows needed for a card of the given pixel height on a grid with this row height and gap. */
export function rowsForHeight(height: number, rowHeight: number, gap: number): number {
  const rows = Math.ceil((height + gap) / (rowHeight + gap));
  return Math.min(Math.max(rows, AUTO_ROWS.min), AUTO_ROWS.max);
}

/**
 * The layout as it is shown: dynamic items take their measured height and the
 * items below make room. Without any, the items are returned untouched.
 */
export function withAutoRows<T extends LayoutItem>(
  items: readonly T[],
  heights: ReadonlyMap<string, number>,
  rowHeight: number,
  gap: number,
): T[] {
  let changed = false;
  const shown = items.map((i) => {
    const height = i.autoHeight ? heights.get(i.id) : undefined;
    if (height === undefined) return i;
    const h = rowsForHeight(height, rowHeight, gap);
    if (h === i.h) return i;
    changed = true;
    return { ...i, h };
  });
  // pushDown copies the items, so their other fields survive.
  return changed ? (pushDown(shown) as T[]) : [...items];
}

/**
 * Turns a layout edited in the shown grid back into the one to store: dynamic
 * items get their stored height again and the grid reflows, so the saved
 * layout never overlaps.
 */
export function toStoredLayout(edited: readonly LayoutItem[], stored: readonly LayoutItem[]): LayoutItem[] {
  const heights = new Map(stored.map((i) => [i.id, i.h]));
  let changed = false;
  const result = edited.map((i) => {
    const h = i.autoHeight ? heights.get(i.id) : undefined;
    if (h === undefined || h === i.h) return i;
    changed = true;
    return { ...i, h };
  });
  return changed ? pushDown(result) : result;
}

/**
 * Switches the dynamic height of item `id`. A dynamic item is freely sized;
 * switching it off reflows the grid around the stored height.
 */
export function setAutoHeight(items: readonly LayoutItem[], id: string, on: boolean): LayoutItem[] {
  const next = items.map((i) => {
    if (i.id !== id) return i;
    const item: LayoutItem = { ...i, autoHeight: on };
    if (on) delete item.size;
    else delete item.autoHeight;
    return item;
  });
  const item = next.find((i) => i.id === id);
  return on || !item ? next : resizeItem(next, id, item.w, item.h);
}

/**
 * Resizes item `id` by dragging an edge. The tile becomes freely sized, except
 * that a very small one takes the size that shows the compact view. Changing
 * the height ends the dynamic height.
 */
export function resizeByDrag(items: readonly LayoutItem[], id: string, w: number, h: number): LayoutItem[] {
  const before = items.find((i) => i.id === id);
  if (!before) return [...items];
  const resized = resizeItem(items, id, w, h);
  const after = resized.find((i) => i.id === id);
  if (!after || (after.w === before.w && after.h === before.h)) return [...items];
  const auto = before.autoHeight && after.h === before.h;
  const small = sizeRect('small');
  return resized.map((i) => {
    if (i.id !== id) return i;
    const item: LayoutItem = { ...i };
    delete item.size;
    if (!auto) {
      delete item.autoHeight;
      if (item.h === sizeRect('strip').h) item.size = 'strip';
      else if (item.w <= small.w && item.h <= small.h) item.size = 'small';
    }
    return item;
  });
}
