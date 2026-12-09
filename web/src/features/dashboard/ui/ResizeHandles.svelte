<script lang="ts" module>
  /** The direction a handle resizes in: width, height or both. */
  export type ResizeAxis = 'x' | 'y' | 'xy';
</script>

<script lang="ts">
  import { t } from '../../../shared/i18n';

  /** Props of the resize handles of a tile in edit mode. */
  interface Props {
    onstart: (axis: ResizeAxis, e: PointerEvent) => void;
  }
  let { onstart }: Props = $props();
</script>

<!-- The edges are for the pointer only; the keyboard resizes the focused tile
     with Shift and the arrow keys. -->
<div class="edge right" data-resize="x" role="presentation" onpointerdown={(e) => onstart('x', e)}></div>
<div class="edge bottom" data-resize="y" role="presentation" onpointerdown={(e) => onstart('y', e)}></div>
<button
  class="corner"
  type="button"
  data-resize="xy"
  aria-label={t('dashboard.resize_widget')}
  title={t('dashboard.resize_widget')}
  onpointerdown={(e) => onstart('xy', e)}
></button>

<style>
  .edge,
  .corner {
    position: absolute;
    z-index: 4;
    touch-action: none;
  }
  /* The hit areas straddle the card's border, half of them in the grid gap. */
  .right {
    top: var(--space-6);
    bottom: var(--space-6);
    right: calc(-1 * var(--space-2));
    width: var(--space-4);
    cursor: ew-resize;
  }
  .bottom {
    left: var(--space-6);
    right: var(--space-6);
    bottom: calc(-1 * var(--space-2));
    height: var(--space-4);
    cursor: ns-resize;
  }
  .edge::after {
    content: '';
    position: absolute;
    top: 50%;
    left: 50%;
    translate: -50% -50%;
    border-radius: 999px;
    background: var(--color-accent);
  }
  .right::after {
    width: var(--space-1);
    height: var(--space-8);
    max-height: 100%;
  }
  .bottom::after {
    width: var(--space-8);
    max-width: 100%;
    height: var(--space-1);
  }
  /* Hit area of at least 24 × 24 px (WCAG 2.5.8), 40 × 40 px on touch
     screens; the visible triangle stays small in the corner (#275). */
  .corner {
    right: 0;
    bottom: 0;
    width: 24px;
    height: 24px;
    padding: 0;
    border: none;
    background: none;
    cursor: nwse-resize;
  }
  .corner::after {
    content: '';
    position: absolute;
    right: 2px;
    bottom: 2px;
    width: 16px;
    height: 16px;
    background: linear-gradient(135deg, transparent 50%, var(--color-accent) 50%);
    border-radius: 0 0 var(--radius-md) 0;
  }
  @media (pointer: coarse) {
    .corner {
      width: 40px;
      height: 40px;
    }
  }
</style>
