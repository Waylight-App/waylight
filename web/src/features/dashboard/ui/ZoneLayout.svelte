<script lang="ts">
  import { t } from '../../../shared/i18n';
  import type { Snippet } from 'svelte';
  import type { Widget } from '../domain/dashboard';
  import { GRID_COLUMNS, MAX_ROWS } from '../domain/layout';
  import { rowsForHeight } from '../domain/autoHeight';
  import ResizeHandles, { type ResizeAxis } from './ResizeHandles.svelte';
  import type { ZoneGroup } from '../domain/zones';

  /** Props of the zone layout of a tab (#619). */
  interface Props {
    groups: ZoneGroup[];
    /** Edit mode: empty zones stay visible as places to move widgets to. */
    editing: boolean;
    /** Renders one widget. */
    item: Snippet<[Widget]>;
    /** Height of one grid row in pixels; the same as the free grid's. */
    rowHeight?: number;
    /** Gap between cells in pixels. */
    gap?: number;
    /** Measured card heights in pixels of the widgets with a dynamic height. */
    heights?: ReadonlyMap<string, number>;
    /** Called once after an edge was dragged, with the new size and the height shown before, in cells. */
    onresize: (widget: Widget, w: number, h: number, shownHeight: number) => void;
  }
  let { groups, editing, item, rowHeight = 56, gap = 12, heights = new Map(), onresize }: Props = $props();

  type Gesture = {
    axis: ResizeAxis;
    widget: Widget;
    startX: number;
    startY: number;
    column: number;
    origin: { w: number; h: number };
  };
  let gesture = $state<Gesture | null>(null);
  let preview = $state<{ w: number; h: number } | null>(null);

  function rows(widget: Widget): number {
    const height = widget.autoHeight ? heights.get(widget.id) : undefined;
    return height === undefined ? widget.h : rowsForHeight(height, rowHeight, gap);
  }

  function cells(widget: Widget): { w: number; h: number } {
    if (preview && gesture?.widget.id === widget.id) return preview;
    return { w: Math.min(widget.w, GRID_COLUMNS), h: rows(widget) };
  }

  function start(widget: Widget, axis: ResizeAxis, e: PointerEvent) {
    if (e.button !== 0) return;
    e.preventDefault();
    const handle = e.currentTarget as HTMLElement;
    handle.setPointerCapture(e.pointerId);
    const grid = handle.closest<HTMLElement>('.cells');
    if (!grid) return;
    const column = (grid.clientWidth + gap) / GRID_COLUMNS;
    const origin = cells(widget);
    gesture = { axis, widget, startX: e.clientX, startY: e.clientY, column, origin };
    preview = origin;
  }

  function move(e: PointerEvent) {
    if (!gesture) return;
    const { axis, origin } = gesture;
    const dx = axis === 'y' ? 0 : Math.round((e.clientX - gesture.startX) / gesture.column);
    const dy = axis === 'x' ? 0 : Math.round((e.clientY - gesture.startY) / (rowHeight + gap));
    preview = {
      w: Math.min(Math.max(origin.w + dx, 1), GRID_COLUMNS),
      h: Math.min(Math.max(origin.h + dy, 1), MAX_ROWS),
    };
  }

  function end() {
    if (!gesture || !preview) return;
    const { widget, origin } = gesture;
    if (preview.w !== origin.w || preview.h !== origin.h) onresize(widget, preview.w, preview.h, origin.h);
    gesture = null;
    preview = null;
  }
</script>

<!-- Zones keep each widget's cell size but not its place: widgets flow in
     the free grid's reading order, so nothing has to be arranged twice. -->
<div
  class="zones"
  style:--row-height="{rowHeight}px"
  style:--gap="{gap}px"
  onpointermove={move}
  onpointerup={end}
  onpointercancel={end}
  role="presentation"
>
  {#each groups as group (group.zone)}
    <section class="zone" aria-labelledby="zone-{group.zone}" data-zone={group.zone}>
      <h2 id="zone-{group.zone}">{t(`dashboard.zone_${group.zone}`)}</h2>
      {#if group.widgets.length > 0}
        <div class="cells">
          {#each group.widgets as widget (widget.id)}
            {@const size = cells(widget)}
            <div class="cell" data-widget-id={widget.id} style:--w={size.w} style:--h={size.h}>
              {@render item(widget)}
              {#if editing}
                <ResizeHandles onstart={(axis, e) => start(widget, axis, e)} />
              {/if}
            </div>
          {/each}
        </div>
      {:else if editing}
        <p class="empty muted">{t('dashboard.zone_empty')}</p>
      {/if}
    </section>
  {/each}
</div>

<style>
  .zones {
    display: flex;
    flex-direction: column;
    gap: var(--space-6);
  }
  .zone h2 {
    margin: 0 0 var(--space-2);
    font-size: var(--fs-xs);
    font-weight: 600;
    color: var(--color-text-subtle);
  }
  .cells {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-auto-rows: var(--row-height);
    grid-auto-flow: row dense;
    gap: var(--gap);
  }
  .cell {
    position: relative;
    grid-column: span var(--w);
    grid-row: span var(--h);
    min-width: 0;
    min-height: 0;
  }
  .empty {
    margin: 0;
    padding: var(--space-3);
    border: 1px dashed var(--color-border);
    border-radius: var(--radius-md);
    text-align: center;
  }
  /* Zones stack on phones: one column, each widget the full width. */
  @media (max-width: 720px) {
    .cells {
      grid-template-columns: minmax(0, 1fr);
    }
    .cell {
      grid-column: 1;
    }
  }
</style>
