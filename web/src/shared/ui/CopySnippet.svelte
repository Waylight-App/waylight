<script lang="ts">
  import { t } from '../i18n';
  import { copyToClipboard } from './clipboard';

  /** Props of a copy-ready code snippet. */
  interface Props {
    code: string;
    label: string;
  }
  let { code, label }: Props = $props();

  let copied = $state(false);
  let copyFailed = $state(false);

  async function copy() {
    // A plain-HTTP page has no Clipboard API: the snippet stays selectable and
    // the button says so instead of claiming success.
    copied = await copyToClipboard(code);
    copyFailed = !copied;
    if (copied) setTimeout(() => (copied = false), 2000);
  }
</script>

<figure class="snippet">
  <!-- Long snippets scroll; tabindex makes the region reachable with the keyboard (WCAG 2.1.1). -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <pre aria-label={label} tabindex="0"><code>{code}</code></pre>
  <button class="btn" type="button" onclick={copy} aria-live="polite">
    {copied ? t('common.copied') : copyFailed ? t('common.copy_failed') : t('common.copy')}
  </button>
</figure>

<style>
  .snippet {
    position: relative;
    margin: var(--space-2) 0;
  }
  pre {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    padding-right: var(--space-12);
    overflow-x: auto;
    border-radius: var(--radius-sm);
    background: var(--color-surface-2, rgba(127, 127, 127, 0.12));
    font-size: var(--fs-xs);
    user-select: all;
  }
  .btn {
    position: absolute;
    top: var(--space-1);
    right: var(--space-1);
  }
</style>
