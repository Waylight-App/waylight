<script lang="ts">
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import StatusDot, { type StatusLevel } from '../../../shared/ui/StatusDot.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import {
    type ProxyHost,
    type ProxyOverview,
    certificateText,
    parseWidgetConfig,
    summaryText,
  } from '../domain/reverseProxy';
  import type { ReverseProxyUseCases } from '../usecase/reverseProxyUseCases';
  import { reverseProxySetup } from './reverseProxySetup';

  /** Props of the reverse proxy widget (#966). */
  interface Props {
    reverseProxy: ReverseProxyUseCases;
    config: Record<string, unknown>;
  }
  let { reverseProxy, config }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseWidgetConfig(config));

  const POLL_MS = 60_000;
  const levels: Record<ProxyHost['state'], StatusLevel> = {
    error: 'failed',
    warning: 'warning',
    ok: 'ok',
    disabled: 'stopped',
  };
  let overview = $state<ProxyOverview | null>(null);
  let error = $state('');
  let unconfigured = $state(false);
  const ending = $derived(overview?.certificates.filter((c) => c.validity !== 'valid') ?? []);

  const load = () =>
    reverseProxy
      .overview(cfg.connectionIds)
      .then((o) => ((overview = o), (error = ''), (unconfigured = false)))
      .catch((err) => {
        unconfigured = err instanceof ApiError && err.status === 404;
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, POLL_MS));
  // svelte-ignore state_referenced_locally
  const setup = reverseProxySetup(reverseProxy);

  const withSource = (name: string, source: string) =>
    overview && overview.sources.length > 1 ? `${name} · ${source}` : name;
</script>

{#snippet row(level: StatusLevel, name: string, source: string, detail: string)}
  <li>
    <StatusDot {level} />
    <span class="name" title={withSource(name, source)}>{name}</span>
    <span class="muted small">{detail}</span>
  </li>
{/snippet}

{#if unconfigured}
  <SetupInPlace
    text={t('reverseproxy.connect')}
    descriptor={setup}
    instance
    ondone={() => void load().catch(() => undefined)}
  />
{:else if error && !overview}
  <p class="error">{error}</p>
{:else if overview}
  {#each overview.sources.filter((s) => s.failed) as s, i (i)}
    <p class="error">{t('reverseproxy.unreachable', { name: s.name })}</p>
  {/each}
  {#if overview.sources.some((s) => !s.failed)}
    {#if ending.length > 0}
      <ul class="certificates" aria-label={t('reverseproxy.certificates')}>
        {#each ending as c, i (i)}
          {@render row(c.validity === 'expired' ? 'failed' : 'warning', c.name, c.source, certificateText(c))}
        {/each}
      </ul>
      {#if overview.expiring > ending.length}
        <p class="muted small">
          {t('reverseproxy.more_certificates', { count: overview.expiring - ending.length })}
        </p>
      {/if}
    {:else if overview.certificates[0]}
      <p class="muted small">
        {t('reverseproxy.next_certificate', { count: overview.certificates[0].daysLeft })}
      </p>
    {/if}
    {#if overview.total > 0}
      <p class="summary" class:failed={overview.errors > 0}>{summaryText(overview)}</p>
      <ul>
        {#each overview.hosts as h, i (i)}
          {@render row(levels[h.state], h.name, h.source, t(`reverseproxy.state.${h.state}`))}
        {/each}
      </ul>
      {#if overview.total > overview.hosts.length}
        <p class="muted small">{t('reverseproxy.more', { count: overview.total - overview.hosts.length })}</p>
      {/if}
    {:else}
      <p class="muted">{t('reverseproxy.empty')}</p>
    {/if}
    {#each overview.sources.filter((s) => s.noCertificates) as s, i (i)}
      <p class="muted small">{t('reverseproxy.no_certificates', { name: s.name })}</p>
    {/each}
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
  .certificates {
    margin-bottom: var(--space-2);
  }
  .summary {
    margin: 0 0 var(--space-2);
    font-size: var(--fs-xs);
  }
  .summary.failed {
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
  .small {
    font-size: var(--fs-xs);
  }
</style>
