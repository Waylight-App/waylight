<script lang="ts">
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import { errorMessage } from '../../../shared/api-client/http';
  import { intlLocale, t } from '../../../shared/i18n';
  import { usePolling } from '../../../shared/refresh';
  import {
    type Countdown,
    isSoon,
    parseCountdownConfig,
    type Remaining,
    remainingAt,
    target,
  } from '../domain/countdown';
  import type { CountdownUseCases } from '../usecase/countdownUseCases';
  import CountdownDialog from './CountdownDialog.svelte';
  import HintChip from '../../../shared/ui/HintChip.svelte';

  /** Props of the countdown widget (#54). */
  interface Props {
    countdown: CountdownUseCases;
    config: Record<string, unknown>;
    /** Guests and kiosk displays only look. */
    readOnly?: boolean;
  }
  let { countdown, config, readOnly = false }: Props = $props();
  const poll = usePolling();

  const cfg = $derived(parseCountdownConfig(config));
  let items = $state<Countdown[]>([]);
  let error = $state('');
  let editing = $state<Countdown | null | undefined>(undefined); // null = new
  let now = $state(new Date());

  async function load() {
    try {
      items = await countdown.list(cfg.graceDays);
      error = '';
    } catch (err) {
      error = errorMessage(err);
      throw err;
    }
  }

  $effect(() => poll(load, 15 * 60_000));

  // The remaining time is computed locally, so a minute tick is enough.
  $effect(() => {
    const timer = setInterval(() => (now = new Date()), 60_000);
    return () => clearInterval(timer);
  });

  function label(r: Remaining): string {
    switch (r.kind) {
      case 'days':
        return t(r.days === 1 ? 'countdown.one_day' : 'countdown.days', { n: r.days });
      case 'hours':
        return t('countdown.hours', { h: r.hours, m: String(r.minutes).padStart(2, '0') });
      case 'today':
        return t('countdown.today');
      case 'past':
        return t('countdown.past');
    }
  }

  function when(c: Countdown): string {
    const opts: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short', year: 'numeric' };
    if (c.time) Object.assign(opts, { hour: '2-digit', minute: '2-digit' });
    return target(c).toLocaleString(intlLocale(), opts);
  }

  async function remove(c: Countdown) {
    if (!confirm(t('common.confirm_delete', { name: c.title }))) return;
    try {
      await countdown.remove(c.id);
      await load();
    } catch (err) {
      error = errorMessage(err);
    }
  }
</script>

{#if error}<p class="error">{error}</p>{/if}
<ul>
  {#each items as c (c.id)}
    {@const r = remainingAt(c, now)}
    <ListRow nowrap urgent={isSoon(r, cfg.highlightDays)} style={r.kind === 'past' ? 'opacity: 0.6' : ''}>
      {#snippet lead()}
        <span class="emoji" aria-hidden="true">
          {#if c.emoji}{c.emoji}{:else}<Icon name="hourglass" size={16} />{/if}
        </span>
      {/snippet}
      {c.title}
      {#snippet sub()}{when(c)}{/snippet}
      {#snippet value()}
        {#if r.kind === 'today'}
          <HintChip lead={label(r)} />
        {:else}
          <span class="left">{label(r)}</span>
        {/if}
      {/snippet}
      {#snippet trail()}
        {#if !readOnly}
          <span class="actions">
            <button
              class="btn btn-icon"
              type="button"
              aria-label={t('countdown.edit_named', { title: c.title })}
              onclick={() => (editing = c)}
            >
              ✎
            </button>
            <button
              class="btn btn-icon"
              type="button"
              aria-label={t('countdown.remove', { title: c.title })}
              onclick={() => remove(c)}
            >
              ✕
            </button>
          </span>
        {/if}
      {/snippet}
    </ListRow>
  {:else}
    <li class="muted">{t('countdown.empty')}</li>
  {/each}
</ul>
{#if !readOnly}
  <button class="btn add" type="button" onclick={() => (editing = null)}>+ {t('countdown.new')}</button>
{/if}

{#if editing !== undefined}
  <CountdownDialog
    {countdown}
    item={editing}
    onsaved={() => load().catch(() => {})}
    onclose={() => (editing = undefined)}
  />
{/if}

<style>
  ul {
    list-style: none;
    margin: 0 0 var(--space-2);
    padding: 0;
  }
  .emoji {
    font-size: var(--fs-md);
    width: 1.6rem;
    text-align: center;
  }
  .left {
    font-weight: 600;
    white-space: nowrap;
  }
  .actions {
    display: flex;
    opacity: 0;
    transition: opacity 0.15s;
  }
  :global(.row:hover) .actions,
  :global(.row:focus-within) .actions {
    opacity: 1;
  }
  @media (hover: none) {
    .actions {
      opacity: 1;
    }
  }
  /* In a narrow widget the hidden buttons would squeeze the title to one
     letter per line, so they lie over the end of the row instead. */
  @media (hover: hover) {
    @container widget (max-width: 280px) {
      .actions {
        position: absolute;
        right: 0;
        background: var(--color-surface);
      }
    }
  }
</style>
