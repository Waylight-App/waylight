<script lang="ts">
  import ListRow from '../../../shared/ui/ListRow.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { t } from '../../../shared/i18n';
  import { errorMessage } from '../../../shared/api-client/http';
  import { type Article, parseReadLaterConfig } from '../domain/readlater';
  import type { ReadLaterUseCases } from '../usecase/readLaterUseCases';
  import ArticleReader from './ArticleReader.svelte';
  import { offerUndo } from '../../../shared/ui/undo.svelte';
  import { SvelteSet } from 'svelte/reactivity';

  /** Unread articles with check-off and a field to save a link (#99). */
  interface Props {
    readlater: ReadLaterUseCases;
    config: Record<string, unknown>;
    /** Guests and kiosk displays only look. */
    readOnly?: boolean;
  }
  let { readlater, config, readOnly = false }: Props = $props();
  const poll = usePolling();
  const cfg = $derived(parseReadLaterConfig(config));

  let articles = $state<Article[]>([]);
  let url = $state('');
  let error = $state('');
  let busy = $state(false);
  let open = $state<Article | null>(null);
  // Articles ticked off as read or archived wait for their undo toast (#867).
  const done = new SvelteSet<string>();
  const shown = $derived(articles.filter((a) => !done.has(a.id)).slice(0, cfg.count));

  function finish(a: Article, status: 'read' | 'archived') {
    const text = t(status === 'read' ? 'readlater.marked_read' : 'readlater.archived', { title: a.title });
    offerUndo(done, a.id, text, () => run(() => readlater.setStatus(a.id, status)));
  }

  const load = () =>
    readlater
      .list('unread')
      .then((a) => ((articles = a), (error = '')))
      .catch((err) => {
        error = errorMessage(err);
        throw err;
      });
  $effect(() => poll(load, 5 * 60_000));

  async function run(action: () => Promise<unknown>) {
    error = '';
    busy = true;
    try {
      await action();
      await load();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

{#if !readOnly}
  <form
    onsubmit={(e) => {
      e.preventDefault();
      run(() => readlater.save(url)).then(() => !error && (url = ''));
    }}
  >
    <input
      class="input"
      type="url"
      bind:value={url}
      placeholder={t('readlater.save_placeholder')}
      aria-label={t('readlater.save_label')}
    />
  </form>
{/if}
{#if busy}<p class="muted small" role="status">{t('readlater.saving')}</p>{/if}
{#if error}<p class="error small" role="alert">{error}</p>{/if}
<ul class="list">
  {#each shown as a (a.id)}
    <ListRow>
      {#snippet lead()}
        <input
          type="checkbox"
          aria-label={t('readlater.mark_read', { title: a.title })}
          disabled={readOnly}
          onchange={() => finish(a, 'read')}
        />
      {/snippet}
      <button class="title" type="button" onclick={async () => (open = await readlater.open(a.id))}>
        {a.title}
      </button>
      {#snippet sub()}{a.site} · {t('readlater.minutes', { n: a.readingMinutes })}{/snippet}
    </ListRow>
  {:else}
    <li class="muted">{t('readlater.empty')}</li>
  {/each}
</ul>
{#if open}
  <ArticleReader
    article={open}
    onclose={() => ((open = null), void load())}
    onarchive={readOnly
      ? undefined
      : () => {
          const a = open;
          open = null;
          if (a) finish(a, 'archived');
        }}
  />
{/if}

<style>
  .list {
    list-style: none;
    margin: var(--space-2) 0 0;
    padding: 0;
  }
  .title {
    max-width: 100%;
    text-align: left;
    background: none;
    border: 0;
    padding: 0;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  /* Stretches the title button over the whole row so the site line is clickable too. */
  .title::after {
    content: '';
    position: absolute;
    inset: 0;
  }
  .small {
    font-size: var(--fs-xs);
  }
</style>
