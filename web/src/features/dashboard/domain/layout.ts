import { t } from '../../../shared/i18n';
import { sizeRect, stepSize, type WidgetSize } from './sizes';
/**
 * Pure layout algorithm of the dashboard grid (see ADR 0007). Items live on
 * a 12-column grid with unbounded rows; gravity pulls every item up as far
 * as possible without overlapping others.
 */

/** Number of grid columns; matches the backend. */
export const GRID_COLUMNS = 12;
/** Maximum height of a widget in rows; matches the backend. */
export const MAX_ROWS = 24;

/** Position and size in grid cells. */
export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** A rectangle that belongs to a widget. */
export interface LayoutItem extends Rect {
  id: string;
  /** Size of the tile (#595); unset for a freely sized tile. */
  size?: WidgetSize;
  /** The height follows the content (#1047); h is the stored height. */
  autoHeight?: boolean;
}

/** Position, size and sizing options of items, without any widget data. */
export function layoutCells(items: readonly LayoutItem[]): LayoutItem[] {
  return items.map(({ id, x, y, w, h, size, autoHeight }) => ({
    id,
    x,
    y,
    w,
    h,
    ...(size ? { size } : {}),
    ...(autoHeight ? { autoHeight } : {}),
  }));
}

const clamp = (v: number, min: number, max: number) => Math.min(Math.max(v, min), max);

/** Reports whether two rectangles share at least one cell. */
export function collides(a: Rect, b: Rect): boolean {
  return a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;
}

/** Forces a rectangle into the grid bounds. */
export function clampRect(r: Rect): Rect {
  const w = clamp(Math.round(r.w), 1, GRID_COLUMNS);
  const h = clamp(Math.round(r.h), 1, MAX_ROWS);
  return { x: clamp(Math.round(r.x), 0, GRID_COLUMNS - w), y: Math.max(0, Math.round(r.y)), w, h };
}

/** Sorts items top-to-bottom, then left-to-right. */
export function sortByPosition<T extends Rect>(items: readonly T[]): T[] {
  return [...items].sort((a, b) => a.y - b.y || a.x - b.x);
}

/**
 * Applies gravity: every item moves up as far as possible. The pinned item
 * (e.g. the one being dragged) keeps its position and others flow around it.
 */
export function compact(items: readonly LayoutItem[], pinnedId?: string): LayoutItem[] {
  const placed: LayoutItem[] = [];
  const pinned = items.find((i) => i.id === pinnedId);
  if (pinned) placed.push({ ...pinned });
  for (const item of sortByPosition(items)) {
    if (item.id === pinnedId) continue;
    const candidate = { ...item, y: 0 };
    while (placed.some((p) => collides(p, candidate))) candidate.y++;
    placed.push(candidate);
  }
  return sortByPosition(placed);
}

/** Moves item `id` to (x, y) and lets the other items make room. */
export function moveItem(items: readonly LayoutItem[], id: string, x: number, y: number): LayoutItem[] {
  const moved = items.map((i) => (i.id === id ? { ...i, ...clampRect({ ...i, x, y }) } : i));
  return compact(compact(moved, id));
}

/** Resizes item `id` to w × h (clamped to the grid) and reflows the layout. */
export function resizeItem(items: readonly LayoutItem[], id: string, w: number, h: number): LayoutItem[] {
  const resized = items.map((i) => (i.id === id ? { ...i, ...clampRect({ ...i, w, h }) } : i));
  return compact(compact(resized, id));
}

/**
 * Gives item `id` a size (#595): its cells become the size's cells and the
 * layout reflows. Without a size the tile keeps its cells and becomes
 * freely sized again. Choosing either ends a dynamic height.
 */
export function setItemSize(
  items: readonly LayoutItem[],
  id: string,
  size: WidgetSize | undefined,
): LayoutItem[] {
  const fixed = items.map((i) => {
    if (i.id !== id) return i;
    const item = { ...i };
    delete item.size;
    delete item.autoHeight;
    return item;
  });
  const item = fixed.find((i) => i.id === id);
  if (!item) return fixed;
  if (!size) {
    // The stored height of a dynamic tile may differ from the one on screen.
    return items.some((i) => i.id === id && i.autoHeight) ? resizeItem(fixed, id, item.w, item.h) : fixed;
  }
  const cells = sizeRect(size);
  return resizeItem(fixed, id, cells.w, cells.h).map((i) => (i.id === id ? { ...i, size } : i));
}

/** Finds the top-most, left-most position where a w × h item fits. */
export function findFreeSpot(items: readonly Rect[], w: number, h: number): Rect {
  const size = clampRect({ x: 0, y: 0, w, h });
  for (let y = 0; ; y++) {
    for (let x = 0; x + size.w <= GRID_COLUMNS; x++) {
      const candidate = { x, y, w: size.w, h: size.h };
      if (!items.some((i) => collides(i, candidate))) return candidate;
    }
  }
}

/** Reports whether two layouts place every item identically. */
export function sameLayout(a: readonly LayoutItem[], b: readonly LayoutItem[]): boolean {
  if (a.length !== b.length) return false;
  const byId = new Map(b.map((i) => [i.id, i]));
  return a.every((i) => {
    const o = byId.get(i.id);
    return (
      !!o &&
      o.x === i.x &&
      o.y === i.y &&
      o.w === i.w &&
      o.h === i.h &&
      o.size === i.size &&
      !o.autoHeight === !i.autoHeight
    );
  });
}

/** Arrow keys understood by keyboardStep. */
export type ArrowKey = 'ArrowLeft' | 'ArrowRight' | 'ArrowUp' | 'ArrowDown';

/**
 * Moves (or with resize=true resizes) item `id` by one cell in the direction
 * of the arrow key. Returns the new layout, or null when nothing changes
 * (e.g. at the grid edge or blocked by gravity).
 */
export function keyboardStep(
  items: readonly LayoutItem[],
  id: string,
  key: ArrowKey,
  resize: boolean,
): LayoutItem[] | null {
  const it = items.find((i) => i.id === id);
  if (!it) return null;
  const dx = key === 'ArrowLeft' ? -1 : key === 'ArrowRight' ? 1 : 0;
  const dy = key === 'ArrowUp' ? -1 : key === 'ArrowDown' ? 1 : 0;
  // Moving down past the next item needs a bigger jump because gravity would
  // pull it straight back: jump below the item underneath.
  let ty = it.y + dy;
  if (!resize && dy > 0) {
    const below = items.filter(
      (o) => o.id !== id && o.y >= it.y + it.h && o.x < it.x + it.w && it.x < o.x + o.w,
    );
    if (below.length) ty = Math.min(...below.map((o) => o.y)) + 1;
  }
  let next: LayoutItem[];
  if (resize && it.size) {
    // A sized tile walks through the sizes instead of growing cell by cell.
    const size = stepSize(it.size, dx + dy > 0);
    if (!size) return null;
    next = setItemSize(items, id, size);
  } else {
    next = resize ? resizeItem(items, id, it.w + dx, it.h + dy) : moveItem(items, id, it.x + dx, ty);
    // A height set by hand ends the dynamic height.
    if (resize && dy !== 0 && it.autoHeight) {
      next = next.map((i) => (i.id === id ? { ...i, autoHeight: false } : i));
    }
  }
  return sameLayout(items, next) ? null : next;
}

/** Human-readable position and size for screen readers. */
export function describeRect(r: Rect): string {
  return t('dashboard.describe_rect', { column: r.x + 1, row: r.y + 1, w: r.w, h: r.h });
}

/**
 * What a screen reader says after a keyboard move or resize (#257), e.g.
 * "Weather moved: column 5, row 2, 4 × 3 cells". changed is false when the
 * widget could not move or grow any further.
 */
export function describeKeyboardStep(name: string, r: Rect, resize: boolean, changed: boolean): string {
  const key = changed
    ? resize
      ? 'dashboard.announce_resized'
      : 'dashboard.announce_moved'
    : resize
      ? 'dashboard.announce_cannot_resize'
      : 'dashboard.announce_cannot_move';
  return t(key, { name, position: describeRect(r) });
}
