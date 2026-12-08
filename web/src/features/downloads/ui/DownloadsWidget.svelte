<script lang="ts">
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import { formatBytes, formatUptime } from '../../../shared/ui/format';
  import { type Download, type DownloadQueue, parseWidgetConfig } from '../domain/downloads';
  import type { DownloadsUseCases } from '../usecase/downloadsUseCases';
  import { downloadsSetup } from './downloadsSetup';

  /** Props of the download queue widget (#964). */
  interface Props {
    downloads: DownloadsUseCases;
    config: Record<string, unknown>;
  }
  let { downloads, config }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseWidgetConfig(config));

  const POLL_MS = 10_000;
  let queue = $state<DownloadQueue | null>(null);
  let error = $state('');
  let unconfigured = $state(false);

  const load = () =>
    downloads
      .queue(cfg.connectionIds)
      .then((q) => ((queue = q), (error = ''), (unconfigured = false)))
      .catch((err) => {
        unconfigured = err instanceof ApiError && err.status === 404;
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, POLL_MS));
  // svelte-ignore state_referenced_locally
  const setup = downloadsSetup(downloads);

  const speed = (bytes: number) => t('downloads.speed', { value: formatBytes(bytes) });

  function detail(d: Download): string {
    const parts = [`${d.progress} %`, t(`downloads.state.${d.state}`)];
    if (d.speed > 0) parts.push(speed(d.speed));
    if (d.timeLeftSeconds > 0) {
      parts.push(t('downloads.time_left', { value: formatUptime(d.timeLeftSeconds) }));
    }
    return parts.join(' · ');
  }
</script>

{#if unconfigured}
  <SetupInPlace
    text={t('downloads.connect')}
    descriptor={setup}
    instance
    ondone={() => void load().catch(() => undefined)}
  />
{:else if error && !queue}
  <p class="error">{error}</p>
{:else if queue}
  <ul class="sources">
    {#each queue.sources as s, i (i)}
      <li>
        <span class="title">{s.name}</span>
        {#if s.failed}<span class="error">{t('downloads.unreachable')}</span>
        {:else}<span class="muted">{speed(s.speed)}</span>{/if}
      </li>
    {/each}
  </ul>
  <ul>
    {#each queue.downloads as d, i (i)}
      <li class="download">
        <span class="title" title={`${d.name} · ${d.source}`}>{d.name}</span>
        <span class="muted small">{detail(d)}</span>
        <div
          class="bar"
          role="progressbar"
          aria-label={d.name}
          aria-valuenow={d.progress}
          aria-valuemin="0"
          aria-valuemax="100"
        >
          <div class="fill" class:active={d.state === 'downloading'} style:width="{d.progress}%"></div>
        </div>
      </li>
    {:else}
      {#if queue.sources.some((s) => !s.failed)}<li class="muted">{t('downloads.empty')}</li>{/if}
    {/each}
  </ul>
  {#if queue.total > queue.downloads.length}
    <p class="muted small">{t('downloads.more', { count: queue.total - queue.downloads.length })}</p>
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
  .sources {
    margin-bottom: var(--space-2);
    font-size: var(--fs-xs);
  }
  .sources li {
    display: flex;
    justify-content: space-between;
    gap: var(--space-2);
  }
  .download {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-1);
    margin-bottom: var(--space-2);
  }
  .title {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }
  .small {
    font-size: var(--fs-xs);
    font-variant-numeric: tabular-nums;
  }
  .bar {
    height: 4px;
    border-radius: 999px;
    background: var(--color-surface-2);
    overflow: hidden;
  }
  .fill {
    height: 100%;
    border-radius: 999px;
    background: var(--color-text-muted);
  }
  .fill.active {
    background: var(--color-accent);
  }
</style>
