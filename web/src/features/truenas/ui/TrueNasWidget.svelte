<script lang="ts">
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import Meter from '../../../shared/ui/Meter.svelte';
  import StatusDot, { type StatusLevel } from '../../../shared/ui/StatusDot.svelte';
  import { formatBytes } from '../../../shared/ui/format';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import {
    type TrueNasAlert,
    type TrueNasOverview,
    parseWidgetConfig,
    poolProblem,
    usagePercent,
  } from '../domain/trueNas';
  import type { TrueNasUseCases } from '../usecase/trueNasUseCases';
  import { trueNasSetup } from './trueNasSetup';

  /** Props of the TrueNAS widget (#967). */
  interface Props {
    trueNas: TrueNasUseCases;
    config: Record<string, unknown>;
  }
  let { trueNas, config }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseWidgetConfig(config));

  const POLL_MS = 60_000;
  const levels: Record<TrueNasAlert['severity'], StatusLevel> = {
    error: 'failed',
    warning: 'warning',
    info: 'stopped',
  };
  let overview = $state<TrueNasOverview | null>(null);
  let error = $state('');
  let unconfigured = $state(false);

  const load = () =>
    trueNas
      .overview(cfg.connectionIds)
      .then((o) => ((overview = o), (error = ''), (unconfigured = false)))
      .catch((err) => {
        unconfigured = err instanceof ApiError && err.status === 404;
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, POLL_MS));
  // svelte-ignore state_referenced_locally
  const setup = trueNasSetup(trueNas);

  const withSource = (name: string, source: string) =>
    overview && overview.sources.length > 1 ? `${name} · ${source}` : name;
</script>

{#if unconfigured}
  <SetupInPlace
    text={t('truenas.connect')}
    descriptor={setup}
    instance
    ondone={() => void load().catch(() => undefined)}
  />
{:else if error && !overview}
  <p class="error">{error}</p>
{:else if overview}
  {#each overview.sources.filter((s) => s.failed) as s, i (i)}
    <p class="error">{t('truenas.failed', { name: s.name })}</p>
  {/each}
  {#if overview.sources.some((s) => !s.failed)}
    {#each overview.pools as p, i (i)}
      {@const percent = usagePercent(p)}
      {@const problem = poolProblem(p)}
      {#if problem}
        <p class="problem" class:warning={p.state === 'warning'}>
          <StatusDot level={p.state === 'warning' ? 'warning' : 'failed'} />
          {withSource(p.name, p.source)}: {problem}
        </p>
      {/if}
      {#if percent !== null}
        <Meter
          label={withSource(p.name, p.source)}
          {percent}
          detail="{formatBytes(p.usedBytes)} / {formatBytes(p.sizeBytes)}"
        />
      {:else}
        <p class="muted small">{t('truenas.no_usage', { name: withSource(p.name, p.source) })}</p>
      {/if}
    {:else}
      <p class="muted">{t('truenas.no_pools')}</p>
    {/each}
    {#if overview.poolTotal > overview.pools.length}
      <p class="muted small">
        {t('truenas.more_pools', { count: overview.poolTotal - overview.pools.length })}
      </p>
    {/if}
    {#if overview.alerts.length > 0}
      <ul aria-label={t('truenas.alerts')}>
        {#each overview.alerts as a, i (i)}
          <li>
            <StatusDot level={levels[a.severity]} label={t(`truenas.severity.${a.severity}`)} />
            <span class="text" title={withSource(a.text, a.source)}>
              {#if overview.sources.length > 1}<span class="muted">{a.source}:</span>{/if}
              {a.text}
            </span>
          </li>
        {/each}
      </ul>
      {#if overview.alertTotal > overview.alerts.length}
        <p class="muted small">
          {t('truenas.more_alerts', { count: overview.alertTotal - overview.alerts.length })}
        </p>
      {/if}
    {:else}
      <p class="muted small">{t('truenas.no_alerts')}</p>
    {/if}
  {/if}
{:else}
  <p class="muted">{t('common.loading')}</p>
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  li {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    margin-bottom: var(--space-2);
  }
  .text {
    min-width: 0;
    overflow: hidden;
    overflow-wrap: anywhere;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    font-size: var(--fs-xs);
  }
  .problem {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0 0 var(--space-2);
    color: var(--color-danger);
    font-size: var(--fs-xs);
  }
  .problem.warning {
    color: var(--color-warning);
  }
  .small {
    font-size: var(--fs-xs);
  }
</style>
