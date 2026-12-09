<script lang="ts" generics="T extends LayoutItem">
  import { t } from '../../../shared/i18n';
  import { announce } from '../../../shared/a11y/live.svelte';
  import type { Snippet } from 'svelte';
  import {
    type ArrowKey,
    describeKeyboardStep,
    describeRect,
    GRID_COLUMNS,
    keyboardStep,
    type LayoutItem,
    layoutCells,
    moveItem,
    sameLayout,
  } from '../domain/layout';
  import { resizeByDrag, toStoredLayout, withAutoRows } from '../domain/autoHeight';
  import ResizeHandles, { type ResizeAxis } from './ResizeHandles.svelte';

  /** Props of the drag & drop grid. */
  interface Props {
    /** Items to render; their x/y/w/h are grid cells. */
    items: T[];
    /** Enables dragging and resizing. */
    editing: boolean;
    /** Height of one grid row in pixels. */
    rowHeight?: number;
    /** Gap between cells in pixels. */
    gap?: number;
    /** Measured card heights in pixels of the items with a dynamic height. */
    heights?: ReadonlyMap<string, number>;
    /** Called once after a drag or resize with the new layout. */
    onlayout: (items: LayoutItem[]) => void;
    /** Renders the content of one item; `handle` must be spread onto the drag handle. */
    item: Snippet<[T, { onpointerdown: (e: PointerEvent) => void }]>;
    /** Accessible name of an item (e.g. the widget title). */
    label?: (item: T) => string;
  }
  let {
    items,
    editing,
    rowHeight = 56,
    gap = 16,
    heights = new Map(),
    onlayout,
    item,
    label = () => t('dashboard.widget'),
  }: Props = $props();

  /** The layout on screen; dynamic items take the rows their content needs. */
  const shown = $derived(withAutoRows(items, heights, rowHeight, gap));

  /** Arrow keys move, Shift + arrow keys resize the focused item. */
  function onkeydown(it: T, e: KeyboardEvent) {
    if (!editing || e.target !== e.currentTarget) return;
    if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(e.key)) return;
    e.preventDefault();
    const base = layoutCells(shown);
    const next = keyboardStep(base, it.id, e.key as ArrowKey, e.shiftKey);
    const r = (next ?? base).find((i) => i.id === it.id);
    if (!r) return;
    // Through the app's shared live region; mouse dragging stays silent.
    announce(describeKeyboardStep(label(it), r, e.shiftKey, next !== null), { repeat: true });
    if (next) onlayout(toStoredLayout(next, items));
  }

  let container: HTMLDivElement;
  let preview = $state<LayoutItem[] | null>(null);

  type Gesture = {
    mode: 'move' | ResizeAxis;
    id: string;
    startX: number;
    startY: number;
    origin: LayoutItem;
    /** The layout when the gesture began: dynamic heights change while a width is dragged. */
    base: LayoutItem[];
  };
  let gesture = $state<Gesture | null>(null);

  const rects = $derived(new Map((preview ?? shown).map((i) => [i.id, i])));

  function cellSize() {
    const width = container.clientWidth;
    return { col: (width - gap * (GRID_COLUMNS - 1)) / GRID_COLUMNS + gap, row: rowHeight + gap };
  }

  function start(mode: Gesture['mode'], target: T, e: PointerEvent) {
    if (!editing || e.button !== 0) return;
    e.preventDefault();
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    const origin = { ...(rects.get(target.id) ?? target) };
    const base = layoutCells(shown);
    gesture = { mode, id: target.id, startX: e.clientX, startY: e.clientY, origin, base };
    preview = base;
  }

  function move(e: PointerEvent) {
    if (!gesture) return;
    const { col, row } = cellSize();
    const dx = Math.round((e.clientX - gesture.startX) / col);
    const dy = Math.round((e.clientY - gesture.startY) / row);
    const { mode, origin: o, base } = gesture;
    if (mode === 'move') preview = moveItem(base, o.id, o.x + dx, o.y + dy);
    else preview = resizeByDrag(base, o.id, o.w + (mode === 'y' ? 0 : dx), o.h + (mode === 'x' ? 0 : dy));
  }

  function end() {
    if (!gesture) return;
    const { base } = gesture;
    gesture = null;
    // A click without movement changes nothing (#272).
    if (preview && !sameLayout(base, preview)) onlayout(toStoredLayout(preview, items));
    preview = null;
  }
</script>

<div
  class="grid"
  class:editing
  bind:this={container}
  style:--row-height="{rowHeight}px"
  style:--gap="{gap}px"
  onpointermove={move}
  onpointerup={end}
  onpointercancel={end}
  role="presentation"
>
  {#each items as it (it.id)}
    {@const r = rects.get(it.id) ?? it}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div
      class="cell"
      data-widget-id={it.id}
      class:active={preview && gesture?.id === it.id}
      tabindex={editing ? 0 : undefined}
      role={editing ? 'group' : undefined}
      aria-roledescription={editing ? t('dashboard.movable_widget') : undefined}
      aria-label={editing
        ? t('dashboard.widget_group_label', { name: label(it), position: describeRect(r) })
        : undefined}
      onkeydown={(e) => onkeydown(it, e)}
      style:grid-area="{r.y + 1} / {r.x + 1} / span {r.h} / span {r.w}"
      style:--span={r.h}
    >
      {@render item(it, { onpointerdown: (e) => start('move', it, e) })}
      {#if editing}
        <ResizeHandles onstart={(axis, e) => start(axis, it, e)} />
      {/if}
    </div>
  {/each}
</div>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-auto-rows: var(--row-height);
    gap: var(--gap);
    min-height: 200px;
    /* A theme's soft light around the widget area (#512); none by default. */
    border-radius: var(--radius-md);
    box-shadow: var(--glow);
  }
  .grid.editing {
    background-image: linear-gradient(to right, transparent calc(100% - 1px), var(--color-border) 0);
    background-size: calc((100% + var(--gap)) / 12) 100%;
    touch-action: none;
    user-select: none;
  }
  .cell {
    position: relative;
    min-width: 0;
    min-height: 0;
  }
  .cell:focus-visible {
    outline: 3px solid var(--color-accent-text);
    outline-offset: 2px;
    border-radius: var(--radius-md);
  }
  .cell.active {
    z-index: 2;
    opacity: 0.85;
  }
</style>
