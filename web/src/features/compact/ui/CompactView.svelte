<script lang="ts">
  import { errorMessage } from '../../../shared/api-client/http';
  import { t } from '../../../shared/i18n';
  import { usePolling } from '../../../shared/refresh';
  import { announce } from '../../../shared/a11y/live.svelte';
  import {
    COMPACT_REFRESH_MS,
    type CompactChoice,
    compactText,
    type CompactState,
    isAlarming,
  } from '../domain/compact';
  import type { CompactUseCases } from '../usecase/compactUseCases';
  import WidgetHeader from '../../../shared/ui/WidgetHeader.svelte';
  import type { IconName } from '../../../shared/ui/icons/paths';

  /** Props of a compact widget view (#595): the widget's short state in one or two lines. */
  interface Props {
    compact: CompactUseCases;
    /** Compact source of the state (see compactSource): GET /api/<module>/compact[?query]. */
    module: string;
    /** Name of the widget, shown in the widget header above the state. */
    title: string;
    /** Icon of the widget kind, shown before the name. */
    icon?: IconName;
    /** One line for strip tiles instead of label, state and detail on separate lines. */
    strip?: boolean;
    /** Reports every loaded state, e.g. for the detail panel or the attention line. */
    onstate?: (state: CompactState) => void;
    /** Offers the state's quick action (#598); off for guests and kiosk displays. */
    actions?: boolean;
  }
  let { compact, module, title, icon, strip = false, onstate, actions = false }: Props = $props();

  let current = $state<CompactState | null>(null);
  let error = $state('');
  let busy = $state(false);
  let actionError = $state('');

  async function load() {
    try {
      const next = await compact.state(module);
      current = next;
      error = '';
      onstate?.(next);
    } catch (err) {
      error = errorMessage(err);
      throw err;
    }
  }

  const poll = usePolling();
  $effect(() => poll(load, COMPACT_REFRESH_MS));

  /**
   * Runs the quick action. A chip is shown as selected at once and goes
   * back when the server refuses; the server's message is shown then.
   */
  async function act(choice?: CompactChoice) {
    const state = current;
    const action = state?.action;
    if (!state || !action || busy) return;
    busy = true;
    actionError = '';
    const before = action.choices;
    if (choice) action.choices = before.map((c) => ({ ...c, selected: c.id === choice.id }));
    try {
      await compact.act(action, choice);
      announce(t('compact.action_done', { action: compactText(choice?.label ?? action.label) }));
      await load().catch(() => undefined);
    } catch (err) {
      action.choices = before;
      actionError = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  const level = $derived(current?.level ?? 'none');
</script>

<div class="compact" class:strip class:empty={current?.empty} data-level={level} data-testid="compact-view">
  <div class="label"><WidgetHeader {title} {icon} /></div>
  {#if current}
    <span class="state">
      {#if isAlarming(level)}
        <span class="dot" aria-hidden="true"></span>
        <span class="sr-only">{t(`compact.level_${level as 'attention' | 'problem'}`)}:</span>
      {/if}
      {compactText(current.title)}
    </span>
    {#if current.detail}<span class="detail">{compactText(current.detail)}</span>{/if}
    {#if actions && current.action}
      {@const action = current.action}
      {#if action.choices.length > 0}
        <span class="actions" role="group" aria-label={compactText(action.label)}>
          {#each action.choices as choice (choice.id)}
            <button
              class="chip"
              type="button"
              aria-pressed={choice.selected}
              disabled={busy}
              onclick={() => act(choice)}
            >
              {compactText(choice.label)}
            </button>
          {/each}
        </span>
      {:else}
        <span class="actions">
          <button class="btn action" type="button" disabled={busy} onclick={() => act()}>
            {compactText(action.label)}
          </button>
        </span>
      {/if}
    {/if}
    {#if actions && current.empty && !current.action}
      <!-- The one action of an empty tile (#860). The whole card is the
           button that opens the widget, where it is added to or connected;
           this cue only names that, so it adds no second tab stop. -->
      <span class="empty-cue" aria-hidden="true">{t('compact.empty_action')}</span>
    {/if}
    {#if actionError}<span class="action-error" role="alert">{actionError}</span>{/if}
  {:else if error}
    <span class="detail" title={error}>{t('compact.unavailable')}</span>
  {:else}
    <span class="detail">{t('compact.loading')}</span>
  {/if}
</div>

<style>
  .compact {
    height: 100%;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: var(--space-1);
    min-width: 0;
  }
  /* Lines keep their height instead of being squeezed into each other when space runs short. */
  .compact > * {
    flex: none;
  }
  /* A small tile has no room for header, state, detail and an action: the detail goes first. */
  @container widget (max-height: 120px) {
    .compact:not(.strip):has(.actions) .detail {
      display: none;
    }
  }
  /* Centred in the strip; label and state share one line height, so they share a baseline too (#794). */
  .compact.strip {
    flex-direction: row;
    align-items: center;
    justify-content: flex-start;
    gap: var(--space-2);
  }
  /* Above the card's stretched "show details" button, so they get the click. */
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    pointer-events: auto;
    min-width: 0;
  }
  .action {
    max-width: 100%;
    padding: var(--space-1) var(--space-2);
    font-size: var(--fs-xs);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chip {
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--color-border);
    border-radius: 999px;
    background: var(--color-surface);
    color: inherit;
    font: inherit;
    font-size: var(--fs-xs);
    cursor: pointer;
  }
  .chip[aria-pressed='true'] {
    border-color: var(--color-accent);
    background: color-mix(in srgb, var(--color-accent) 15%, transparent);
  }
  /* An empty tile stays quiet (#860): its state reads like a hint, not a value. */
  .empty .state {
    font-weight: 400;
    color: var(--color-text-subtle);
  }
  .empty-cue {
    align-self: flex-start;
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--color-border);
    border-radius: 999px;
    font-size: var(--fs-xs);
    color: var(--color-accent-text);
    white-space: nowrap;
  }
  .strip .empty-cue {
    align-self: center;
  }
  .action-error {
    color: var(--color-danger);
    font-size: var(--fs-xs);
    pointer-events: auto;
  }
  .label {
    min-width: 0;
  }
  .strip .label {
    flex: none;
    max-width: 50%;
  }
  .state,
  .detail {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .state {
    font-size: var(--fs-md);
    line-height: var(--lh-md);
    font-weight: 600;
    display: flex;
    align-items: baseline;
    gap: var(--space-1);
  }
  .strip .state {
    font-size: inherit;
    line-height: var(--lh-sm);
  }
  .detail {
    color: var(--color-text-subtle);
    font-size: var(--fs-sm);
  }
  /* Colour only for what needs action (#593): amber for attention, red for a problem. */
  .dot {
    flex: none;
    width: 0.5rem;
    height: 0.5rem;
    border-radius: 50%;
    align-self: center;
  }
  [data-level='attention'] .dot {
    background: var(--color-warning);
  }
  [data-level='problem'] .dot {
    background: var(--color-danger);
  }
  [data-level='attention'] .detail {
    color: var(--color-warning);
  }
  [data-level='problem'] .detail {
    color: var(--color-danger);
  }
</style>
