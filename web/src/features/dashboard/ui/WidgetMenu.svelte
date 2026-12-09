<script lang="ts">
  import { t } from '../../../shared/i18n';
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import { WIDGET_SIZES, type WidgetSize } from '../domain/sizes';
  import { ZONES, type Zone } from '../domain/zones';

  /** Props of the edit menu of a widget; an action that is left out is not offered. */
  interface Props {
    title: string;
    size?: WidgetSize;
    onsize?: (size: WidgetSize | undefined) => void;
    autoHeight?: boolean;
    onautoheight?: (on: boolean) => void;
    zone?: Zone;
    onzone?: (zone: Zone) => void;
    onsettings?: () => void;
    onduplicate?: () => void;
    ondelete: () => void;
  }
  let {
    title,
    size,
    onsize,
    autoHeight = false,
    onautoheight,
    zone,
    onzone,
    onsettings,
    onduplicate,
    ondelete,
  }: Props = $props();

  const id = $props.id();
  let button = $state<HTMLButtonElement>();
  let panel = $state<HTMLDivElement>();
  let open = $state(false);

  /** Puts the panel under its button, above it where the window ends. */
  function place() {
    if (!panel || !button) return;
    const at = button.getBoundingClientRect();
    const { offsetWidth: width, offsetHeight: height } = panel;
    const below = at.bottom + height <= window.innerHeight;
    panel.style.left = `${Math.max(0, Math.min(at.right - width, window.innerWidth - width))}px`;
    panel.style.top = `${below ? at.bottom : Math.max(0, at.top - height)}px`;
  }

  function run(action: () => void) {
    panel?.hidePopover();
    action();
  }
</script>

<svelte:window onresize={() => panel?.hidePopover?.()} />

<button
  bind:this={button}
  class="btn btn-icon"
  type="button"
  popovertarget={id}
  aria-haspopup="dialog"
  aria-expanded={open}
  aria-label={t('dashboard.widget_menu', { name: title })}
  title={t('dashboard.widget_menu', { name: title })}
  onpointerdown={(e) => e.stopPropagation()}
>
  ⋯
</button>
<!-- The popover sits in the top layer, so the card cannot cut it off. Its
     events must not start a drag or end the edit mode. -->
<div
  bind:this={panel}
  {id}
  class="panel"
  popover="auto"
  role="dialog"
  tabindex="-1"
  aria-label={t('dashboard.widget_menu', { name: title })}
  onpointerdown={(e) => e.stopPropagation()}
  onkeydown={(e) => e.stopPropagation()}
  ontoggle={(e) => {
    open = e.newState === 'open';
    if (!open) return;
    place();
    // With the focus inside, Escape closes the menu and not the edit mode.
    panel?.focus();
  }}
>
  {#if onautoheight}
    <label class="row">
      <input type="checkbox" checked={autoHeight} onchange={(e) => onautoheight(e.currentTarget.checked)} />
      {t('dashboard.auto_height')}
    </label>
  {/if}
  {#if onsize}
    <select
      class="input"
      aria-label={t('dashboard.widget_size', { name: title })}
      value={size ?? ''}
      onchange={(e) => onsize((e.currentTarget.value || undefined) as WidgetSize | undefined)}
    >
      <option value="">{t('dashboard.size_free')}</option>
      {#each WIDGET_SIZES as s (s.size)}
        <option value={s.size}>{t(`dashboard.mobile_size_${s.size}`)}</option>
      {/each}
    </select>
  {/if}
  {#if onzone}
    <select
      class="input"
      aria-label={t('dashboard.widget_zone', { name: title })}
      value={zone}
      onchange={(e) => onzone(e.currentTarget.value as Zone)}
    >
      {#each ZONES as z (z)}
        <option value={z}>{t(`dashboard.zone_${z}`)}</option>
      {/each}
    </select>
  {/if}
  {#if onsettings}
    <button class="row" type="button" onclick={() => run(onsettings)}>
      <Icon name="gear" size={16} />
      {t('dashboard.widget_settings')}
    </button>
  {/if}
  {#if onduplicate}
    <button class="row" type="button" onclick={() => run(onduplicate)}>
      <Icon name="copy" size={16} />
      {t('dashboard.duplicate_widget')}
    </button>
  {/if}
  <button class="row danger" type="button" onclick={() => run(ondelete)}>
    <Icon name="trash" size={16} />
    {t('dashboard.remove_widget')}
  </button>
</div>

<style>
  .panel {
    position: fixed;
    inset: auto;
    margin: 0;
    min-width: 220px;
    padding: var(--space-1);
    background: var(--color-surface);
    color: var(--color-text);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-pop);
    font-size: var(--fs-sm);
    font-weight: 400;
    cursor: default;
  }
  .panel:popover-open {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 32px;
    padding: var(--space-2) var(--space-3);
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .row:hover,
  .row:focus-visible {
    background: var(--color-surface-2);
  }
  .row.danger {
    color: var(--color-danger);
  }
</style>
