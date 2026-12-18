<script lang="ts">
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import { errorMessage } from '../../../shared/api-client/http';
  import { intlLocale, t } from '../../../shared/i18n';
  import { usePolling } from '../../../shared/refresh';
  import { type Birthday, parseConfig, SOON_DAYS, SYNCED_SOURCES, whenKey } from '../domain/birthdays';
  import type { BirthdaysUseCases } from '../usecase/birthdaysUseCases';
  import BirthdayDialog from './BirthdayDialog.svelte';

  /** Props of the birthdays widget (#287). */
  interface Props {
    birthdays: BirthdaysUseCases;
    config: Record<string, unknown>;
    /** Guests and kiosk displays only look. */
    readOnly?: boolean;
  }
  let { birthdays, config, readOnly = false }: Props = $props();
  const poll = usePolling();

  const cfg = $derived(parseConfig(config));
  let items = $state<Birthday[]>([]);
  let error = $state('');
  let adding = $state(false);

  async function load() {
    try {
      items = await birthdays.upcoming(cfg.limit);
      error = '';
    } catch (err) {
      error = errorMessage(err);
      throw err;
    }
  }

  // The list only changes at midnight or after a sync; an hourly refresh is plenty.
  $effect(() => poll(load, 60 * 60_000));

  function when(b: Birthday): string {
    const w = whenKey(b.inDays);
    return t(w.key, w.n === undefined ? {} : { n: w.n });
  }

  function date(b: Birthday): string {
    // Built from the parts so the time zone cannot shift the day.
    return new Date(2000, b.month - 1, b.day).toLocaleDateString(intlLocale(), {
      day: 'numeric',
      month: 'long',
    });
  }

  async function remove(b: Birthday) {
    if (!confirm(t('common.confirm_delete', { name: b.name }))) return;
    try {
      await birthdays.remove(b.id);
      await load();
    } catch (err) {
      error = errorMessage(err);
    }
  }
</script>

{#if error}<p class="error">{error}</p>{/if}
<ul>
  {#each items as b (b.id)}
    <!-- The value is accent text for the coming week (#818). -->
    <ListRow nowrap urgent={b.inDays < SOON_DAYS}>
      <span class:today={b.inDays === 0}>{b.name}</span>
      {#snippet sub()}{date(b)}{#if b.age > 0}&nbsp;· {t('birthdays.turns', { age: b.age })}{/if}{/snippet}
      {#snippet value()}{when(b)}{/snippet}
      {#snippet trail()}
        <span class="actions">
          {#if SYNCED_SOURCES.includes(b.source)}
            <span class="muted small" title={t('birthdays.from_book')} aria-label={t('birthdays.from_book')}>
              <Icon name="cloud" size={16} />
            </span>
          {:else if !readOnly}
            <button
              class="btn btn-icon"
              type="button"
              aria-label={t('birthdays.remove', { name: b.name })}
              onclick={() => remove(b)}
            >
              ✕
            </button>
          {/if}
        </span>
      {/snippet}
    </ListRow>
  {:else}
    <li class="muted">{t('birthdays.empty')}</li>
  {/each}
</ul>
{#if !readOnly}
  <button class="btn add" type="button" onclick={() => (adding = true)}>+ {t('birthdays.new')}</button>
{/if}

{#if adding}
  <BirthdayDialog {birthdays} onsaved={() => load().catch(() => {})} onclose={() => (adding = false)} />
{/if}

<style>
  ul {
    list-style: none;
    margin: 0 0 var(--space-2);
    padding: 0;
  }
  .today {
    font-weight: 600;
    color: var(--color-accent-text);
  }
  /* Actions lie over the end of the row and show on hover or focus, so the value keeps the right edge. */
  .actions {
    position: absolute;
    inset: 50% 0 auto auto;
    transform: translateY(-50%);
    display: flex;
    background: var(--color-surface);
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.15s;
  }
  :global(.row:hover) .actions,
  .actions:focus-within {
    opacity: 1;
    pointer-events: auto;
  }
  @media (hover: none) {
    .actions {
      position: static;
      transform: none;
      opacity: 1;
      pointer-events: auto;
    }
  }
</style>
