<script lang="ts">
  import SetupInPlace from '../../../shared/setup/SetupInPlace.svelte';
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import { useHeaderMeta } from '../../../shared/ui/widgetHeaderMeta';
  import { usePolling } from '../../../shared/refresh';
  import { intlLocale, t } from '../../../shared/i18n';
  import { ApiError, errorMessage } from '../../../shared/api-client/http';
  import { type PaperlessInbox, addedDay, parseWidgetConfig } from '../domain/paperless';
  import type { PaperlessUseCases } from '../usecase/paperlessUseCases';
  import { paperlessSetup } from './paperlessSetup';

  /** Props of the Paperless-ngx widget (#969). */
  interface Props {
    paperless: PaperlessUseCases;
    config: Record<string, unknown>;
  }
  let { paperless, config }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseWidgetConfig(config));

  const POLL_MS = 60_000;
  let inbox = $state<PaperlessInbox | null>(null);
  let error = $state('');
  let unconfigured = $state(false);

  const load = () =>
    paperless
      .inbox(cfg.connectionIds)
      .then((i) => ((inbox = i), (error = ''), (unconfigured = false)))
      .catch((err) => {
        unconfigured = err instanceof ApiError && err.status === 404;
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, POLL_MS));
  // svelte-ignore state_referenced_locally
  const setup = paperlessSetup(paperless);

  const setMeta = useHeaderMeta();
  $effect(() => {
    if (!inbox || inbox.sources.every((s) => s.failed)) return setMeta(null);
    setMeta({ text: t('paperless.in_inbox', { count: inbox.count }), tone: 'neutral' });
  });
</script>

{#if unconfigured}
  <SetupInPlace
    text={t('paperless.connect')}
    descriptor={setup}
    instance
    ondone={() => void load().catch(() => undefined)}
  />
{:else if error && !inbox}
  <p class="error">{error}</p>
{:else if inbox}
  {#each inbox.sources.filter((s) => s.failed) as s, i (i)}
    <p class="error">{t('paperless.failed', { name: s.name })}</p>
  {/each}
  {#if inbox.documents.length > 0}
    <ul>
      {#each inbox.documents as d, i (i)}
        <ListRow nowrap title={d.title}>
          <a href={d.url} target="_blank" rel="noopener noreferrer">{d.title}</a>
          {#snippet value()}{addedDay(d, intlLocale())}{/snippet}
        </ListRow>
      {/each}
    </ul>
    {#if inbox.count > inbox.documents.length}
      <p class="muted more">{t('paperless.more', { count: inbox.count - inbox.documents.length })}</p>
    {/if}
  {:else if inbox.sources.some((s) => !s.failed)}
    <p class="muted">{t('paperless.empty')}</p>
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
  .more {
    margin: var(--space-1) 0 0;
    font-size: var(--fs-xs);
  }
</style>
