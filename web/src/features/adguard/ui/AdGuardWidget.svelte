<script lang="ts">
  import { type ChoiceLoader, savedConnections } from '../../../shared/connection/connection';
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import { adguardSetup } from './adguardSetup';
  import type { FoundService } from '../../../shared/setup/setup';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import { formatCount } from '../../../shared/ui/format';
  import Meter from '../../../shared/ui/Meter.svelte';
  import {
    type AdGuardStats,
    PAUSE_MINUTES,
    type PauseMinutes,
    parseWidgetConfig,
    pauseMinutesLeft,
    providerName,
  } from '../domain/adguard';
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import type { AdGuardUseCases } from '../usecase/adguardUseCases';

  /** Props of the AdGuard widget. */
  interface Props {
    adguard: AdGuardUseCases;
    config: Record<string, unknown>;
    /** AdGuard Home found in the home network for the setup (#627). */
    discover?: () => Promise<FoundService[]>;
    /** Saved connections to offer in the setup, and storing the choice (#709). */
    connections?: ChoiceLoader;
    onsave?: (config: Record<string, unknown>) => Promise<void>;
  }
  let { adguard, config, discover, connections, onsave }: Props = $props();
  const provider = $derived(parseWidgetConfig(config).provider);
  const connection = $derived(parseWidgetConfig(config).connectionId);
  const poll = usePolling();
  const setup = $derived(adguardSetup(adguard, provider, discover));
  // Bumped after the setup assistant saved, so the effect loads again.
  let reload = $state(0);

  const POLL_MS = 60_000;
  let stats = $state<AdGuardStats | null>(null);
  let error = $state('');
  let unconfigured = $state(false);
  // Pausing (#177) is offered only when the server allows it for the provider.
  let canPause = $state(false);
  let pausing = $state(false);
  let now = $state(new Date());
  const minutesLeft = $derived(stats ? pauseMinutesLeft(stats.pausedUntil, now) : 0);

  $effect(() => {
    void adguard
      .settings(provider)
      .then((s) => (canPause = s.configured && s.canPause))
      .catch(() => (canPause = false));
  });
  // The remaining pause time counts down between polls.
  $effect(() => {
    if (!stats?.pausedUntil) return;
    const id = setInterval(() => (now = new Date()), 15_000);
    return () => clearInterval(id);
  });

  async function pause(minutes: PauseMinutes) {
    if (!confirm(t('adguard.pause_confirm', { name: providerName(provider), minutes }))) return;
    pausing = true;
    try {
      stats = await adguard.pause(provider, minutes, connection);
      now = new Date();
      error = '';
    } catch (err) {
      error = errorMessage(err);
    } finally {
      pausing = false;
    }
  }

  $effect(() => {
    void reload;
    const load = () =>
      adguard
        .stats(provider, connection)
        .then((s) => ((stats = s), (now = new Date()), (error = ''), (unconfigured = false)))
        .catch((err) => {
          unconfigured = err instanceof ApiError && err.status === 404;
          error = errorMessage(err);
          throw err;
        });
    return poll(load, POLL_MS);
  });
</script>

{#if unconfigured}
  {#key provider}
    <SetupInPlace
      text={t('adguard.connect_under_settings', { name: providerName(provider) })}
      descriptor={setup}
      instance
      connections={savedConnections([provider], connections, config, onsave)}
      ondone={() => {
        reload++;
        void adguard
          .settings(provider)
          .then((s) => (canPause = s.configured && s.canPause))
          .catch(() => undefined);
      }}
    />
  {/key}
{:else if error && !stats}
  <p class="error">{error}</p>
{:else if stats}
  <div class="numbers" class:two={stats.avgProcessingMs === null}>
    <div><strong>{formatCount(stats.queries)}</strong><span class="muted">{t('adguard.queries')}</span></div>
    <div><strong>{formatCount(stats.blocked)}</strong><span class="muted">{t('adguard.blocked')}</span></div>
    {#if stats.avgProcessingMs !== null}
      <div>
        <strong>{t('adguard.ms', { value: stats.avgProcessingMs.toFixed(1) })}</strong><span class="muted">
          {t('adguard.avg')}
        </span>
      </div>
    {/if}
  </div>
  <Meter
    label={stats.protectionEnabled ? t('adguard.blocked_label') : t('adguard.protection_disabled')}
    percent={stats.blockedPercent}
    detail="{stats.blockedPercent.toFixed(1)} %"
  />
  {#if stats.topBlocked.length}
    <ul class="top">
      {#each stats.topBlocked as d (d.domain)}
        <ListRow nowrap>
          {d.domain}
          {#snippet value()}{formatCount(d.count)}{/snippet}
        </ListRow>
      {/each}
    </ul>
  {/if}
  {#if minutesLeft > 0}
    <p class="paused" role="status">⏸ {t('adguard.paused_left', { minutes: minutesLeft })}</p>
  {:else if canPause && stats.protectionEnabled}
    <div class="pause" role="group" aria-label={t('adguard.pause')}>
      <span class="muted small">{t('adguard.pause')}</span>
      {#each PAUSE_MINUTES as m (m)}
        <button
          class="btn"
          type="button"
          disabled={pausing}
          aria-label={t('adguard.pause_for', { minutes: m })}
          onclick={() => pause(m)}
        >
          {t('adguard.minutes_short', { minutes: m })}
        </button>
      {/each}
    </div>
  {/if}
  {#if stats.error}<p class="error small">{stats.error}</p>{/if}
  {#if error}<p class="error small" role="alert">{error}</p>{/if}
{:else}
  <p class="muted">{t('adguard.loading')}</p>
{/if}

<style>
  .numbers {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    text-align: center;
    margin-bottom: var(--space-3);
  }
  .numbers.two {
    grid-template-columns: repeat(2, 1fr);
  }
  .numbers div {
    display: flex;
    flex-direction: column;
  }
  .numbers strong {
    font-size: clamp(1.1rem, 9cqmin, 3rem);
  }
  /* A dynamic height leaves cqmin to the width. */
  :global(.auto) .numbers strong {
    font-size: var(--fs-md);
  }
  .numbers span,
  .small {
    font-size: var(--fs-xs);
  }
  .pause {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    flex-wrap: wrap;
    margin: var(--space-2) 0;
  }
  .pause .btn {
    padding: var(--space-1) var(--space-2);
    font-size: var(--fs-xs);
  }
  .paused {
    margin: var(--space-2) 0;
    color: var(--color-warning);
    font-weight: 600;
  }
  .top {
    list-style: none;
    margin: 0;
    padding: 0;
    font-size: var(--fs-xs);
  }
</style>
