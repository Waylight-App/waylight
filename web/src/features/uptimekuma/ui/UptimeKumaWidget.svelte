<script lang="ts">
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import { type MonitorOverview, parseWidgetConfig, summaryText } from '../domain/uptimeKuma';
  import type { UptimeKumaUseCases } from '../usecase/uptimeKumaUseCases';
  import { uptimeKumaSetup } from './uptimeKumaSetup';

  /** Props of the Uptime Kuma widget (#965). */
  interface Props {
    uptimeKuma: UptimeKumaUseCases;
    config: Record<string, unknown>;
  }
  let { uptimeKuma, config }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseWidgetConfig(config));

  const POLL_MS = 30_000;
  let overview = $state<MonitorOverview | null>(null);
  let error = $state('');
  let unconfigured = $state(false);

  const load = () =>
    uptimeKuma
      .monitors(cfg.connectionIds)
      .then((o) => ((overview = o), (error = ''), (unconfigured = false)))
      .catch((err) => {
        unconfigured = err instanceof ApiError && err.status === 404;
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, POLL_MS));
  // svelte-ignore state_referenced_locally
  const setup = uptimeKumaSetup(uptimeKuma);
</script>

{#if unconfigured}
  <SetupInPlace
    text={t('uptimekuma.connect')}
    descriptor={setup}
    instance
    ondone={() => void load().catch(() => undefined)}
  />
{:else if error && !overview}
  <p class="error">{error}</p>
{:else if overview}
  {#each overview.sources.filter((s) => s.failed) as s, i (i)}
    <p class="error">{t('uptimekuma.unreachable', { name: s.name })}</p>
  {/each}
  {#if overview.total > 0}
    <p class="summary" class:down={overview.down > 0}>{summaryText(overview)}</p>
    <ul>
      {#each overview.monitors as m, i (i)}
        <li data-state={m.state}>
          <span class="dot" aria-hidden="true"></span>
          <span class="name" title={overview.sources.length > 1 ? `${m.name} · ${m.source}` : m.name}>
            {m.name}
          </span>
          <span class="muted state">{t(`uptimekuma.state.${m.state}`)}</span>
        </li>
      {/each}
    </ul>
    {#if overview.total > overview.monitors.length}
      <p class="muted state">{t('uptimekuma.more', { count: overview.total - overview.monitors.length })}</p>
    {/if}
  {:else if overview.sources.some((s) => !s.failed)}
    <p class="muted">{t('uptimekuma.empty')}</p>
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
  .summary {
    margin: 0 0 var(--space-2);
    font-size: var(--fs-xs);
  }
  .summary.down {
    color: var(--color-danger);
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .state {
    font-size: var(--fs-xs);
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 999px;
    background: var(--color-text-muted);
  }
  li[data-state='up'] .dot {
    background: var(--color-success);
  }
  li[data-state='down'] .dot {
    background: var(--color-danger);
  }
  li[data-state='pending'] .dot {
    background: var(--color-warning);
  }
</style>
