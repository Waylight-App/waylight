<script lang="ts">
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import StatusDot from '../../../shared/ui/StatusDot.svelte';
  import { useHeaderMeta } from '../../../shared/ui/widgetHeaderMeta';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import {
    type PortainerOverview,
    environmentSummary,
    indicator,
    parseWidgetConfig,
    unlistedContainers,
  } from '../domain/portainer';
  import type { PortainerUseCases } from '../usecase/portainerUseCases';
  import { portainerSetup } from './portainerSetup';

  /** Props of the Portainer widget (#968). */
  interface Props {
    portainer: PortainerUseCases;
    config: Record<string, unknown>;
  }
  let { portainer, config }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseWidgetConfig(config));

  const POLL_MS = 30_000;
  let overview = $state<PortainerOverview | null>(null);
  let error = $state('');
  let unconfigured = $state(false);

  const load = () =>
    portainer
      .overview(cfg.connectionIds)
      .then((o) => ((overview = o), (error = ''), (unconfigured = false)))
      .catch((err) => {
        unconfigured = err instanceof ApiError && err.status === 404;
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, POLL_MS));
  // svelte-ignore state_referenced_locally
  const setup = portainerSetup(portainer);

  // The totals go to the card header; trouble colours it, as in the Docker widget.
  const setMeta = useHeaderMeta();
  $effect(() => {
    const environments = overview?.environments.filter((e) => e.state === 'ok') ?? [];
    if (!overview || environments.length === 0) return setMeta(null);
    const sum = (key: 'running' | 'stopped' | 'unhealthy') => environments.reduce((n, e) => n + e[key], 0);
    const unhealthy = sum('unhealthy');
    const parts = [
      t('portainer.running', { count: sum('running') }),
      t('portainer.stopped', { count: sum('stopped') }),
    ];
    if (unhealthy) parts.push(t('portainer.unhealthy', { count: unhealthy }));
    const down = overview.environments.some((e) => e.state === 'down');
    setMeta({ text: parts.join(' · '), tone: unhealthy || down ? 'danger' : 'neutral' });
  });
</script>

{#if unconfigured}
  <SetupInPlace
    text={t('portainer.connect')}
    descriptor={setup}
    instance
    ondone={() => void load().catch(() => undefined)}
  />
{:else if error && !overview}
  <p class="error">{error}</p>
{:else if overview}
  {#each overview.sources.filter((s) => s.failed) as s, i (i)}
    <p class="error">{t('portainer.failed', { name: s.name })}</p>
  {/each}
  {#each overview.environments as e, i (i)}
    <section>
      <h4>
        {e.name}{#if overview.sources.length > 1}<span class="muted"> · {e.source}</span>{/if}
      </h4>
      <p
        class="summary"
        class:muted={e.state !== 'down' && e.state !== 'unreadable'}
        class:bad={e.state === 'down'}
      >
        {environmentSummary(e)}
      </p>
      {#if e.countsOnly}
        <p class="muted summary">{t('portainer.counts_only')}</p>
      {/if}
      {#if e.containers.length > 0}
        <ul>
          {#each e.containers as c, j (j)}
            <ListRow nowrap title={c.status}>
              {#snippet lead()}<StatusDot level={indicator(c)} label={c.state} />{/snippet}
              {c.name}
              {#snippet value()}<span class="status">{c.status}</span>{/snippet}
            </ListRow>
          {/each}
        </ul>
      {/if}
      {#if unlistedContainers(e) > 0}
        <p class="muted summary">{t('portainer.more_containers', { count: unlistedContainers(e) })}</p>
      {/if}
    </section>
  {:else}
    {#if overview.sources.some((s) => !s.failed)}
      <p class="muted">{t('portainer.no_environments')}</p>
    {/if}
  {/each}
  {#if overview.omittedEnvironments > 0}
    <p class="muted summary">
      {t('portainer.more_environments', { count: overview.omittedEnvironments })}
    </p>
  {/if}
{:else}
  <p class="muted">{t('common.loading')}</p>
{/if}

<style>
  section {
    margin-bottom: var(--space-3);
  }
  h4 {
    margin: 0;
    font-size: var(--fs-sm);
    overflow-wrap: anywhere;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  .summary {
    margin: 0 0 var(--space-1);
    font-size: var(--fs-xs);
  }
  .bad {
    color: var(--color-danger);
  }
  .status {
    white-space: nowrap;
  }
</style>
