<script lang="ts">
  import { t } from '../../../shared/i18n';
  import { useHeaderMeta } from '../../../shared/ui/widgetHeaderMeta';
  import { blockedAsMixedContent, checkAddress, parseEmbedConfig, reloadKey, SANDBOX } from '../domain/embed';

  /** Props of the embed widget (#990). */
  interface Props {
    config: Record<string, unknown>;
    /** Passed by the dashboard; the frame document is addressed by it. */
    widgetId?: string;
  }
  let { config, widgetId = '' }: Props = $props();

  const cfg = $derived(parseEmbedConfig(config));
  const address = $derived(checkAddress(cfg.url, location.host));

  const setMeta = useHeaderMeta();
  $effect(() => setMeta({ text: cfg.title }));
</script>

{#if !cfg.url}
  <p class="muted">{t('embed.not_set_up')}</p>
{:else if 'problem' in address}
  <p class="error">{t(`embed.problem_${address.problem}`)}</p>
{:else}
  <div class="embed">
    {#if blockedAsMixedContent(address.url, location.protocol)}
      <p class="muted grow">{t('embed.mixed_content')}</p>
    {:else}
      <!-- The server's document frames the page; the query reloads it after a change. -->
      <iframe
        class="grow"
        src={`/api/embed/widgets/${encodeURIComponent(widgetId)}?v=${reloadKey(address.url)}`}
        title={cfg.title || new URL(address.url).host}
        sandbox={SANDBOX}
        allow="fullscreen"
        loading="lazy"
      ></iframe>
    {/if}
    <p class="foot">
      <span>{t('embed.stays_empty')}</span>
      <a href={address.url} target="_blank" rel="noopener noreferrer">{t('embed.open')}</a>
    </p>
  </div>
{/if}

<style>
  .embed {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    height: 100%;
    min-height: 8rem;
  }
  .grow {
    flex: 1;
    min-height: 0;
  }
  iframe {
    width: 100%;
    border: 0;
    border-radius: var(--radius-sm);
  }
  /* The frame would swallow the pointer while a card is dragged over it. */
  :global(.widget:has(header.draggable)) iframe {
    pointer-events: none;
  }
  p {
    margin: 0;
  }
  .foot {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    min-width: 0;
    font-size: var(--fs-xs);
    color: var(--color-text-subtle);
  }
  .foot span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .foot a {
    flex: none;
  }
</style>
