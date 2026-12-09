<script lang="ts">
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import EmptyState from '../../../shared/ui/EmptyState.svelte';
  import WasteSetup from './WasteSetup.svelte';
  import { useMaySetUp } from '../../../shared/setup/setup';
  import { takeSetupTurn } from '../../../shared/setup/walk.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { intlLocale, t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import { dueLabel, isDueSoon, type WasteOverview } from '../domain/waste';
  import type { WasteUseCases } from '../usecase/wasteUseCases';

  /** Props of the waste widget. */
  interface Props {
    waste: WasteUseCases;
  }
  let { waste }: Props = $props();
  const poll = usePolling();
  const allowed = useMaySetUp(false);

  const POLL_MS = 30 * 60_000;
  let overview = $state<WasteOverview | null>(null);
  let error = $state('');
  let unconfigured = $state(false);
  let now = $state(new Date());
  let setupOpen = $state(false);
  let reload = $state(0);
  const endTurn = takeSetupTurn(
    () => allowed && unconfigured,
    () => (setupOpen = true),
  );

  $effect(() => {
    void reload;
    const load = () =>
      waste
        .upcoming()
        .then((o) => ((overview = o), (now = new Date()), (error = ''), (unconfigured = false)))
        .catch((err) => {
          unconfigured = err instanceof ApiError && err.status === 404;
          error = errorMessage(err);
          throw err;
        });
    return poll(load, POLL_MS);
  });

  const date = (d: Date) =>
    d.toLocaleDateString(intlLocale(), { weekday: 'short', day: 'numeric', month: 'numeric' });
</script>

{#if unconfigured}
  <EmptyState text={t('waste.add_the_ics_link_of_your')}>
    {#if allowed}
      <button class="btn btn-primary" type="button" onclick={() => (setupOpen = true)}>
        {t('common.set_up')}
      </button>
    {/if}
  </EmptyState>
  {#if setupOpen}
    <WasteSetup
      {waste}
      onclose={() => {
        setupOpen = false;
        endTurn();
      }}
      ondone={() => {
        setupOpen = false;
        reload++;
        endTurn();
      }}
    />
  {/if}
{:else if error && !overview}
  <p class="error">{error}</p>
{:else if overview}
  <ul class="types">
    {#each overview.types as t (t.label)}
      <ListRow nowrap class="type {isDueSoon(t, now) ? 'soon' : ''}" style="--type-color: {t.color}">
        {#snippet lead()}<span class="icon" aria-hidden="true">
            {#if t.icon}{t.icon}{:else}<Icon name="trash" size={16} />{/if}
          </span>{/snippet}
        {t.label}
        {#snippet value()}
          <span class="when">
            <strong>{dueLabel(t.daysUntil)}</strong>
            {#if t.dates[0] && t.daysUntil > 1}<span class="small">{date(t.dates[0])}</span>{/if}
          </span>
        {/snippet}
      </ListRow>
    {:else}
      <li class="muted">{t('waste.no_upcoming_collections')}</li>
    {/each}
  </ul>
  {#if overview.error}<p class="error small">{overview.error}</p>{/if}
  {#if overview.endsOn}<p class="warning small">
      {t('waste.calendar_ends', { date: date(overview.endsOn) })}
    </p>{/if}
{:else}
  <p class="muted">{t('waste.loading')}</p>
{/if}

<style>
  .warning {
    color: var(--color-warning);
  }
  .types {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  /* The row element belongs to the shared ListRow, so it is styled globally. */
  .types :global(.type) {
    padding-left: var(--space-2);
    border-left: 4px solid var(--type-color);
  }
  .types :global(.type.soon) {
    background: color-mix(in srgb, var(--type-color) 22%, transparent);
    font-weight: 600;
  }
  /* The tinted background of a due type lowers the contrast of the subtle value colour. */
  .types :global(.type.soon .when) {
    color: var(--color-text);
  }
  .when {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 0 var(--space-1);
    align-items: baseline;
  }
  .small {
    font-size: var(--fs-xs);
  }
</style>
