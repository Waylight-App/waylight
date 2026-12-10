<script lang="ts">
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import { t } from '../../../shared/i18n';
  import { scrollFocusable } from '../../../shared/a11y/scrollFocusable';
  import type { Snippet } from 'svelte';
  import WidgetHeader from '../../../shared/ui/WidgetHeader.svelte';
  import { provideWidgetIcon } from '../../../shared/ui/widgetIcon';
  import { provideHeaderMeta } from '../../../shared/ui/widgetHeaderMeta';
  import { provideHeaderAction } from '../../../shared/ui/widgetHeaderAction';
  import { provideWidgetStatus } from '../../../shared/ui/widgetStatus';
  import { provideWidgetKind } from '../../../shared/setup/walk.svelte';
  import type { IconName } from '../../../shared/ui/icons/paths';
  import type { WidgetSize } from '../domain/sizes';
  import type { Zone } from '../domain/zones';
  import WidgetMenu from './WidgetMenu.svelte';

  /** Props of the card that wraps every widget. */
  interface Props {
    title: string;
    /** The widget kind; the setup walk of the onboarding finds its widget by it. */
    kind?: string;
    /** Icon of the widget kind, shown before the title. */
    icon?: IconName;
    editing: boolean;
    /** Spread onto the title bar so it acts as drag handle in edit mode. */
    handle: { onpointerdown: (e: PointerEvent) => void };
    /** Opens the widget settings; omitted for widgets without settings. */
    onsettings?: () => void;
    /** Opens the short help of the widget kind (#678); omitted where none is offered. */
    onhelp?: () => void;
    ondelete: () => void;
    /** Copies the widget including its configuration. */
    onduplicate?: () => void;
    /** Hides the title bar outside edit mode (e.g. for the search bar). */
    chromeless?: boolean;
    /**
     * Shows the compact view (#595): no title bar outside edit mode, since
     * the compact view names the widget itself.
     */
    compact?: boolean;
    /** Opens the detail panel; makes the whole card a button outside edit mode. */
    onopen?: (opener: HTMLElement) => void;
    /** Size of the tile (#595); with onsize the edit menu offers the sizes. */
    size?: WidgetSize;
    onsize?: (size: WidgetSize | undefined) => void;
    /** The card is as high as its content (#1047); with onautoheight the edit menu offers it. */
    autoHeight?: boolean;
    onautoheight?: (on: boolean) => void;
    /** Reports the height in pixels the card needs while autoHeight is set. */
    onheight?: (height: number) => void;
    /** Zone of the tile on a zoned tab (#619); with onzone the edit menu offers the zones. */
    zone?: Zone;
    onzone?: (zone: Zone) => void;
    /** Reports the size of the content box, so the view can fall back to compact. */
    onbox?: (width: number, height: number) => void;
    children: Snippet;
  }
  let {
    title,
    kind,
    icon,
    editing,
    handle,
    onsettings,
    onhelp,
    ondelete,
    onduplicate,
    chromeless = false,
    compact = false,
    onopen,
    size,
    onsize,
    autoHeight = false,
    onautoheight,
    onheight,
    zone,
    onzone,
    onbox,
    children,
  }: Props = $props();

  provideWidgetIcon(() => icon);
  provideWidgetKind(() => kind);
  const headerMeta = provideHeaderMeta();
  const headerAction = provideHeaderAction();
  const status = provideWidgetStatus();
  $effect(() => {
    status.hidden = editing;
  });
  let content = $state<HTMLElement>();
  $effect(() => {
    const el = content;
    const report = onbox;
    if (!el || !report || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(([entry]) => {
      if (entry) report(entry.contentRect.width, entry.contentRect.height);
    });
    observer.observe(el);
    return () => observer.disconnect();
  });
  let card = $state<HTMLElement>();
  let body = $state<HTMLElement>();
  $effect(() => {
    const [outer, box, inner, report] = [card, content, body, onheight];
    if (!autoHeight || !outer || !box || !inner || !report || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(() => {
      if (!inner.offsetHeight) return;
      const { paddingTop, paddingBottom } = getComputedStyle(box);
      // Everything around the content box (header and border) plus the content itself.
      const around = outer.offsetHeight - box.clientHeight;
      report(around + parseFloat(paddingTop) + parseFloat(paddingBottom) + inner.offsetHeight);
    });
    observer.observe(inner);
    return () => observer.disconnect();
  });
</script>

{#snippet helpButton(floating = false)}
  {#if onhelp}
    <button
      class="btn btn-icon help"
      class:floating
      class:editing
      type="button"
      aria-haspopup="dialog"
      aria-label={t('dashboard.widget_help', { name: title })}
      title={t('dashboard.widget_help', { name: title })}
      onpointerdown={(e) => e.stopPropagation()}
      onclick={onhelp}
    >
      ?
    </button>
  {/if}
{/snippet}

{#snippet headerActions()}
  {#if headerAction.action && !editing}
    {@const a = headerAction.action}
    <button
      class="btn btn-icon"
      type="button"
      aria-label={a.label}
      title={a.label}
      onpointerdown={(e) => e.stopPropagation()}
      onclick={a.onclick}
    >
      <Icon name={a.icon} size={16} />
    </button>
  {/if}
  {#if editing}
    <WidgetMenu
      {title}
      {size}
      {onsize}
      {autoHeight}
      {onautoheight}
      {zone}
      {onzone}
      {onsettings}
      {onduplicate}
      {ondelete}
    />
  {/if}
{/snippet}

<article
  bind:this={card}
  class="widget card"
  class:auto={autoHeight}
  class:chromeless={chromeless && !editing}
  class:compact={compact && !editing}
  class:own-header={editing && (compact || chromeless)}
  class:openable={!!onopen && !editing}
  class:strip-header={size === 'strip' && (editing || (!compact && !chromeless))}
>
  {#if editing || (!chromeless && !compact)}
    <!-- Dragging is pointer-only; settings and remove buttons stay keyboard accessible. -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <header class:draggable={editing} onpointerdown={handle.onpointerdown}>
      <WidgetHeader
        {title}
        {icon}
        meta={headerMeta.meta?.text}
        metaTone={headerMeta.meta?.tone}
        titleAction={onhelp ? helpButton : undefined}
        action={editing || headerAction.action ? headerActions : undefined}
      />
    </header>
  {/if}
  <div class="content" bind:this={content} use:scrollFocusable={title}>
    <div class="body" bind:this={body}>{@render children()}</div>
  </div>
  <!-- Without a title bar the help button sits in the corner, above the
       stretched details button, so it is reachable outside edit mode (#857). -->
  {#if !editing && (chromeless || compact)}{@render helpButton(true)}{/if}
  {#if onopen && !editing}
    <!-- The whole card opens the details; a stretched button keeps one tab stop
         and leaves room for quick actions above it (#598). -->
    <button
      class="open"
      type="button"
      aria-haspopup="dialog"
      aria-label={t('dashboard.open_details', { name: title })}
      onclick={(e) => onopen(e.currentTarget)}
    ></button>
  {/if}
</article>

<style>
  .widget {
    position: relative;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    opacity: var(--widget-opacity);
    /* A 1 px hairline sets the card off (#792); .card draws the border. */
    border-color: var(--color-widget-border);
  }
  .widget.chromeless {
    background: transparent;
    border-color: transparent;
    box-shadow: none;
  }
  header {
    padding: var(--space-6) var(--space-6) 0;
    display: flex;
    flex-direction: column;
    justify-content: center;
  }
  /* In edit mode a compact view starts below the header row instead of being
     centred in the card, so it cannot spill up behind the title. */
  header.draggable + .content > .body {
    height: auto;
  }
  /* A strip that shows its header row (edit mode, or a widget without a
     compact view) has no room for content: the header is centred in the
     56 px with the same space above and below (#821). */
  .strip-header header {
    flex: 1;
    padding-block: 0;
  }
  .strip-header .content {
    flex: none;
    height: 0;
    padding-block: 0;
  }
  /* In edit mode the card's header row names the widget, so a compact view or
     a chromeless widget that draws its own header would show it twice. */
  .own-header .body :global(.compact > .label),
  .own-header .body :global(.widget-header) {
    display: none;
  }
  header.draggable {
    cursor: grab;
  }
  /* The help stays quiet until the card is hovered or the button focused,
     so a dashboard of widgets does not show a row of question marks. */
  .help {
    color: var(--color-text-subtle);
    opacity: 0;
    transition: opacity 0.15s;
  }
  .widget:hover .help,
  .help.editing,
  .help:focus-visible {
    opacity: 1;
  }
  .help.floating {
    position: absolute;
    top: var(--space-2);
    right: var(--space-2);
    z-index: 3;
  }
  @media (hover: none) {
    .help {
      opacity: 1;
    }
  }
  /* The content area is a size container: widgets size text and layout
     relative to their own box (cqi/cqh/cqmin, @container widget …) instead
     of the viewport, so they scale when the widget is resized. */
  .content {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: var(--space-4) var(--space-6) var(--space-6);
    container: widget / size;
  }
  /* Content that scrolls fades out at the bottom edge while more follows
     (#923): a scroll-driven animation masks the last 32 px and drops the
     mask at the end. Without overflow the timeline is inactive, so nothing
     fades; browsers without scroll timelines show the plain edge. */
  @supports (animation-timeline: scroll()) {
    .content {
      animation: scroll-fade linear both;
      animation-timeline: scroll(self block);
    }
  }
  @keyframes scroll-fade {
    0%,
    95% {
      mask-image: linear-gradient(to bottom, currentColor calc(100% - var(--space-8)), transparent);
    }
    100% {
      mask-image: none;
    }
  }
  .body {
    height: 100%;
    font-size: clamp(var(--fs-sm), 0.7rem + 1.2cqmin, 1.3rem);
  }
  /* A compact card has no header row of its own: the content holds the header and is centred in the card. */
  .compact .content {
    padding: var(--space-3) var(--space-6);
  }
  /* Clicks fall through the content to the stretched "show details" button
     below it; only controls that opt in with pointer-events: auto (quick
     actions, #598) take them. */
  .openable .content {
    position: relative;
    z-index: 2;
    pointer-events: none;
  }
  .open {
    position: absolute;
    inset: 0;
    z-index: 1;
    padding: 0;
    border: none;
    border-radius: inherit;
    background: transparent;
    cursor: pointer;
  }
  .open:hover {
    background: color-mix(in srgb, var(--color-accent) 6%, transparent);
  }
  .open:focus-visible {
    outline: 3px solid var(--color-accent-text);
    outline-offset: -3px;
  }
  .chromeless .content {
    padding: 0;
    overflow: visible;
  }
  .chromeless .body {
    height: 100%;
  }
  /* With a dynamic height the card follows the content, so only the width can
     be used as container size. */
  .auto .content {
    container-type: inline-size;
  }
  /* Without a fixed height, cqmin would follow the width and enlarge the
     text, so it keeps one size; --figure-size does the same for large figures. */
  .auto .body {
    height: auto;
    font-size: var(--fs-sm);
    --figure-size: var(--fs-md);
  }
  /* Cards on a phone use 16 px padding (#771). */
  @media (max-width: 639px) {
    header {
      padding: var(--space-4) var(--space-4) 0;
    }
    .content {
      padding: var(--space-4);
    }
    .compact .content {
      padding: var(--space-3) var(--space-4);
    }
  }
  /* Stacked on phones the height comes from the content, so only the width
     can be used as container size. */
  @media (max-width: 720px) {
    .content {
      container-type: inline-size;
    }
    .body {
      height: auto;
    }
  }
</style>
