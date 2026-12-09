<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { t } from '../shared/i18n';
  import { errorMessage } from '../shared/api-client/http';
  import {
    CAPTURE_TARGETS,
    type CaptureForm,
    type CaptureTarget,
    initialForm,
    pageHost,
    parseShared,
  } from '../features/capture/domain/capture';
  import { faviconUrl, type Folder } from '../features/bookmarks/domain/bookmark';
  import type { QuickResult } from '../features/quickactions/usecase/quickActionsUseCases';
  import { captureCommand } from './capture';
  import type { Container } from './container';

  /**
   * /capture (#66, #902): saves what the bookmarklet, the share target or
   * the browser extension hands over. Opening the page changes nothing;
   * only the explicit Save does.
   */
  interface Props {
    container: Container;
  }
  let { container }: Props = $props();

  type Key = Parameters<typeof t>[0];

  /** Seconds a popup stays open after saving, unless the user acts. */
  const AUTO_CLOSE_SECONDS = 3;
  const SECOND_MS = 1000;

  let form = $state<CaptureForm>(initialForm(parseShared(location.search)));
  let error = $state('');
  let busy = $state(false);
  let saved = $state<QuickResult | null>(null);
  let undone = $state(false);
  let folders = $state<Folder[]>([]);
  let iconFailed = $state(false);
  let remaining = $state(0);
  let timer: ReturnType<typeof setInterval> | undefined;
  let title = $state<HTMLInputElement>();
  $effect(() => title?.focus());

  // Opened by the bookmarklet or the extension as a popup: it can close itself.
  const closable = window.opener !== null || history.length <= 1;

  const label: Record<CaptureTarget, Key> = {
    bookmark: 'capture.bookmark',
    todo: 'capture.todo',
    note: 'capture.note',
  };
  const saveLabel: Record<CaptureTarget, Key> = {
    bookmark: 'capture.save_bookmark',
    todo: 'capture.save_todo',
    note: 'capture.save_note',
  };
  const savedLabel: Record<CaptureTarget, Key> = {
    bookmark: 'capture.saved_bookmark',
    todo: 'capture.saved_todo',
    note: 'capture.saved_note',
  };

  const host = $derived(pageHost(form.url));
  const icon = $derived(faviconUrl(form.url));
  const folderName = $derived(folders.find((f) => f.id === form.folderId)?.name ?? '');
  const place = $derived(
    folderName ? t('capture.in_folder', { folder: folderName }) : t('capture.no_folder'),
  );

  onMount(async () => {
    try {
      folders = (await container.bookmarks.list()).folders.filter((f) => f.mine);
    } catch {
      // Without the bookmarks module the folder choice is left out.
      folders = [];
    }
  });

  function stopCountdown() {
    clearInterval(timer);
    timer = undefined;
    remaining = 0;
  }
  onDestroy(stopCountdown);

  function startCountdown() {
    if (!closable) return;
    remaining = AUTO_CLOSE_SECONDS;
    timer = setInterval(() => {
      remaining -= 1;
      if (remaining <= 0) {
        stopCountdown();
        window.close();
      }
    }, SECOND_MS);
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    const command = captureCommand(form, new Date());
    if (!command) {
      error = t('capture.missing');
      return;
    }
    busy = true;
    error = '';
    try {
      saved = await container.quickActions.execute(command);
      startCountdown();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function undo() {
    stopCountdown();
    await saved?.undo?.();
    undone = true;
  }

  // A popup must not turn into the dashboard: it opens in a tab and closes.
  function openDashboard(e: MouseEvent) {
    if (!closable) return;
    e.preventDefault();
    window.open('/', '_blank', 'noopener');
    window.close();
  }

  function onKey(e: KeyboardEvent) {
    if (e.key === 'Escape' && closable) {
      window.close();
      return;
    }
    // Any other interaction keeps the window open.
    if (timer) stopCountdown();
  }
</script>

<svelte:window onkeydown={onKey} onpointerdown={() => timer && stopCountdown()} />

<div class="capture">
  <header>
    <svg
      class="lamp"
      width="24"
      height="24"
      viewBox="0 0 28 28"
      fill="none"
      stroke="currentColor"
      stroke-width="2.2"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path d="M14 3v4" /><path d="M8 7h12l2 10H6L8 7z" /><path d="M11 17v2a3 3 0 0 0 6 0v-2" /><path
        d="M3 24h22"
      />
    </svg>
    {#if saved}
      <span class="title">{t('capture.title')}</span>
    {:else}
      <h1 class="title">{t('capture.title')}</h1>
    {/if}
    {#if closable}
      <button class="close" type="button" aria-label={t('capture.close')} onclick={() => window.close()}>
        <svg
          width="16"
          height="16"
          viewBox="0 0 16 16"
          fill="none"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          aria-hidden="true"
        >
          <path d="M4 4l8 8M12 4l-8 8" />
        </svg>
      </button>
    {/if}
  </header>

  {#if saved}
    <main class="done">
      <div class="check" aria-hidden="true">
        <svg
          width="16"
          height="16"
          viewBox="0 0 16 16"
          fill="none"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M3.5 8.5l3 3 6-7" />
        </svg>
      </div>
      <h1 aria-live="polite">{undone ? t('capture.undone') : t(savedLabel[form.target])}</h1>
      {#if !undone}
        <p class="muted">
          {form.title || host}{#if form.target === 'bookmark'}<br />{t('capture.saved_in', {
              folder: place,
            })}{/if}
        </p>
      {/if}
      <div class="row">
        {#if saved.undo && !undone}<button class="btn" type="button" onclick={undo}>
            {t('capture.undo')}
          </button>{/if}
        <a class="btn" href="/" onclick={openDashboard}>{t('capture.dashboard')}</a>
      </div>
    </main>
    {#if closable}
      <footer>
        <span class="hint">{remaining > 0 ? t('capture.closes_in', { n: remaining }) : ''}</span>
        <button class="btn btn-primary" type="button" onclick={() => window.close()}>
          {t('capture.close')}
        </button>
      </footer>
    {/if}
  {:else}
    <form id="capture-form" onsubmit={save}>
      {#if host}
        <div class="preview">
          <div class="favicon">
            {#if icon && !iconFailed}
              <img src={icon} alt="" width="16" height="16" onerror={() => (iconFailed = true)} />
            {:else}
              <svg
                width="16"
                height="16"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <circle cx="8" cy="8" r="6" /><path d="M2 8h12M8 2c2 2 2 10 0 12M8 2c-2 2-2 10 0 12" />
              </svg>
            {/if}
          </div>
          <div class="page">
            <span class="page-title">{form.title || host}</span>
            <span class="muted small">{host}</span>
          </div>
        </div>
      {/if}

      <fieldset>
        <legend>{t('capture.as')}</legend>
        <div class="targets">
          {#each CAPTURE_TARGETS as target (target)}
            <label class:active={form.target === target}>
              <input type="radio" bind:group={form.target} value={target} />
              {#if target === 'bookmark'}
                <svg
                  width="16"
                  height="16"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.5"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <path d="M4 2h8v12l-4-3-4 3z" />
                </svg>
              {:else if target === 'todo'}
                <svg
                  width="16"
                  height="16"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.5"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <rect x="2.5" y="2.5" width="11" height="11" rx="2" /><path d="M5.5 8l2 2 3-4" />
                </svg>
              {:else}
                <svg
                  width="16"
                  height="16"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.5"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <path d="M3 2.5h7l3 3v8H3z" /><path d="M5.5 8h5M5.5 10.5h3" />
                </svg>
              {/if}
              {t(label[target])}
            </label>
          {/each}
        </div>
      </fieldset>

      <label class="field">
        <span>{t('capture.name')}</span><input
          class="input"
          bind:this={title}
          bind:value={form.title}
          maxlength="200"
        />
      </label>

      {#if form.target === 'bookmark' && folders.length > 0}
        <label class="field">
          <span>{t('capture.add_to')}</span><select class="input" bind:value={form.folderId}>
            <option value="">{t('capture.no_folder')}</option>
            {#each folders as f (f.id)}
              <option value={f.id}>{t('capture.in_folder', { folder: f.name })}</option>
            {/each}
          </select>
        </label>
      {/if}

      {#if form.target === 'note'}
        <label class="field">
          <span>{t('capture.text')}</span><textarea class="input" rows="4" bind:value={form.text}></textarea>
        </label>
      {/if}

      {#if form.target !== 'todo'}
        <details class="link" open={!form.url}>
          <summary>{t('capture.edit_link')}</summary>
          <label class="field">
            <span>{t('capture.url')}</span><input class="input" type="url" bind:value={form.url} />
          </label>
        </details>
      {/if}

      {#if error}<p class="error" role="alert">{error}</p>{/if}
    </form>
    <footer>
      <span class="hint">{t(closable ? 'capture.keys_popup' : 'capture.keys')}</span>
      {#if closable}
        <button class="btn" type="button" onclick={() => window.close()}>{t('capture.cancel')}</button>
      {:else}
        <a class="btn" href="/">{t('capture.cancel')}</a>
      {/if}
      <button class="btn btn-primary" type="submit" form="capture-form" disabled={busy}>
        {t(saveLabel[form.target])}
      </button>
    </footer>
  {/if}
</div>

<style>
  .capture {
    max-width: 520px;
    min-height: 100vh;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    background: var(--color-bg);
    color: var(--color-text);
    font-size: var(--fs-sm);
  }
  header,
  footer {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-4) var(--space-6);
  }
  header {
    border-bottom: 1px solid var(--color-border);
  }
  footer {
    border-top: 1px solid var(--color-border);
  }
  .lamp {
    color: var(--color-accent);
    flex-shrink: 0;
  }
  .title {
    flex-grow: 1;
    margin: 0;
    font-family: var(--font-display);
    font-size: var(--fs-md);
    font-weight: 600;
  }
  .close {
    width: 44px;
    height: 44px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    cursor: pointer;
  }
  .close:hover {
    background: var(--color-surface-2);
  }
  form {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding: var(--space-6);
  }
  .preview {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
  }
  .favicon {
    width: 40px;
    height: 40px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: var(--radius-sm);
    background: var(--color-surface-2);
    color: var(--color-text-muted);
  }
  .page {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .page-title {
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .muted {
    margin: 0;
    color: var(--color-text-muted);
  }
  .small,
  .hint,
  legend,
  .field span,
  summary {
    font-size: var(--fs-xs);
  }
  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend,
  .field span {
    margin-bottom: var(--space-2);
    padding: 0;
    color: var(--color-text-muted);
    font-weight: 500;
  }
  .targets {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--space-1);
    padding: var(--space-1);
    border-radius: 999px;
    background: var(--color-surface-2);
  }
  .targets label {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    height: 40px;
    border-radius: 999px;
    color: var(--color-text-muted);
    font-weight: 500;
    cursor: pointer;
  }
  .targets label.active {
    background: var(--color-accent);
    color: var(--color-accent-contrast);
    font-weight: 600;
  }
  .targets label:has(:focus-visible) {
    outline: 2px solid var(--color-accent-text);
    outline-offset: 2px;
  }
  .targets input {
    position: absolute;
    opacity: 0;
    width: 1px;
    height: 1px;
  }
  .field {
    display: flex;
    flex-direction: column;
  }
  .field .input {
    min-height: 44px;
    border-color: var(--color-border-strong);
    background: var(--color-surface);
  }
  .link {
    color: var(--color-text-muted);
  }
  .link summary {
    cursor: pointer;
  }
  .link[open] summary {
    margin-bottom: var(--space-3);
  }
  .error {
    margin: 0;
    color: var(--color-danger);
  }
  .hint {
    flex-grow: 1;
    color: var(--color-text-muted);
  }
  footer .btn,
  .row .btn {
    min-height: 44px;
    border-radius: 999px;
    color: var(--color-text);
    text-decoration: none;
  }
  footer .btn-primary {
    padding: 0 var(--space-6);
    color: var(--color-accent-contrast);
  }
  .done {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-4);
    padding: var(--space-6);
    text-align: center;
  }
  .done h1 {
    margin: 0;
    font-family: var(--font-display);
    font-size: var(--fs-md);
    font-weight: 600;
  }
  .check {
    width: 48px;
    height: 48px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 999px;
    background: var(--color-accent);
    color: var(--color-accent-contrast);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: var(--space-2);
  }
</style>
