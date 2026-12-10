<script lang="ts">
  import { t } from '../../../shared/i18n';
  import { errorMessage } from '../../../shared/api-client/http';
  import { type Bookmark, iconSrc, initials } from '../domain/bookmark';
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import {
    addQuickLink,
    MAX_QUICK_LINKS,
    parseQuickLinksConfig,
    quickLinks,
    SHORTCUT_LINKS,
  } from '../domain/quickLinks';
  import type { BookmarksUseCases } from '../usecase/bookmarksUseCases';
  import type { QuickLinkTargets } from '../usecase/quickLinkTargets';
  import QuickLinkAdd from './QuickLinkAdd.svelte';

  /** Props of the quick links widget (#859). */
  interface Props {
    bookmarks: BookmarksUseCases;
    /** Where the links are published for the digits 1 to 9. */
    targets: QuickLinkTargets;
    config: Record<string, unknown>;
    /** Whether the viewer may change this widget. */
    editable?: boolean;
    onsave?: (config: Record<string, unknown>) => Promise<void>;
  }
  let { bookmarks, targets, config, editable = false, onsave }: Props = $props();

  const cfg = $derived(parseQuickLinksConfig(config));
  let all = $state<Bookmark[] | null>(null);
  let error = $state('');

  const load = () =>
    bookmarks
      .list()
      .then((l) => ((all = l.bookmarks), (error = '')))
      .catch((err) => (error = errorMessage(err)));

  $effect(() => {
    load();
  });

  const links = $derived(all ? quickLinks(all, cfg) : []);
  const canAdd = $derived(editable && !!onsave && !!all && links.length < MAX_QUICK_LINKS);
  let adding = $state(false);

  async function added(id: string) {
    const ids = addQuickLink(links, id);
    await load();
    await onsave?.({ ...config, ids });
  }
  // Only web links open from the keyboard, like the launcher.
  const isWeb = (url: string) => /^https?:\/\//i.test(url);

  const owner = Symbol('quick-links');
  $effect(() =>
    targets.set(
      owner,
      links.map((b) => (isWeb(b.url) ? b.url : '')),
    ),
  );
</script>

{#if error}<p class="error">{error}</p>{/if}
{#if all && links.length === 0}
  <p class="muted">{t('quicklinks.empty')}</p>
{/if}
{#if links.length > 0 || canAdd}
  <ul class="tiles">
    {#each links as b, i (b.id)}
      {@const icon = iconSrc(b)}
      {@const key = i < SHORTCUT_LINKS ? String(i + 1) : ''}
      <li>
        <a
          class="tile"
          href={b.url}
          target="_blank"
          rel="noopener noreferrer"
          title={key ? t('quicklinks.key_hint', { title: b.title, key }) : b.title}
          aria-keyshortcuts={key || undefined}
        >
          <!-- The favicon covers the initials; a failed load removes it. -->
          <span class="icon" aria-hidden="true">
            {initials(b.title)}{#if icon}<img
                src={icon}
                alt=""
                width="32"
                height="32"
                loading="lazy"
                referrerpolicy="no-referrer"
                onerror={(e) => (e.currentTarget as HTMLImageElement).remove()}
              />{/if}
          </span>
          <span class="name">{b.title}</span>
          {#if key}<kbd aria-hidden="true">{key}</kbd>{/if}
        </a>
      </li>
    {/each}
    {#if canAdd}
      <li>
        <button class="tile add" type="button" onclick={() => (adding = true)}>
          <span class="icon" aria-hidden="true"><Icon name="plus" size={16} /></span>
          <span class="name">{t('quicklinks.add')}</span>
        </button>
      </li>
    {/if}
  </ul>
{/if}

{#if adding}
  <QuickLinkAdd {bookmarks} onadded={added} onclose={() => (adding = false)} />
{/if}

<style>
  .tiles {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(6.5rem, 1fr));
    gap: var(--space-2);
  }
  .tile {
    position: relative;
    display: grid;
    justify-items: center;
    align-content: start;
    gap: var(--space-2);
    padding: var(--space-2);
    border-radius: var(--radius-sm);
    color: inherit;
    text-decoration: none;
    text-align: center;
  }
  .tile:hover,
  .tile:focus-visible {
    background: var(--color-surface-2);
  }
  .add {
    width: 100%;
    border: 0;
    background: none;
    font: inherit;
    cursor: pointer;
  }
  .add .icon {
    border: 1px dashed var(--color-text-subtle);
    background: none;
    color: var(--color-accent-text);
  }
  .add .name {
    color: var(--color-text-muted);
  }
  .icon {
    position: relative;
    display: grid;
    place-items: center;
    width: 48px;
    height: 48px;
    border-radius: var(--radius-sm);
    background: var(--color-surface-2);
    color: var(--color-text-muted);
    font-size: var(--fs-xs);
    font-weight: 600;
  }
  .icon img {
    position: absolute;
    inset: 0;
    box-sizing: border-box;
    width: 100%;
    height: 100%;
    padding: var(--space-2);
    border-radius: inherit;
    background: var(--color-icon-plate);
  }
  /* The full name wraps instead of being cut off. */
  .name {
    font-size: var(--fs-xs);
    overflow-wrap: anywhere;
  }
  kbd {
    position: absolute;
    top: var(--space-1);
    left: var(--space-1);
    font: inherit;
    font-size: var(--fs-xs);
    color: var(--color-text-subtle);
  }
  /* Small and strip tiles: icons only in a row; the name stays in the tooltip
     and the link's accessible name. */
  @container widget (max-height: 88px) or (max-width: 280px) {
    .tiles {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-1);
    }
    .tile {
      padding: var(--space-1);
    }
    .icon {
      width: 32px;
      height: 32px;
    }
    .icon img {
      padding: var(--space-1);
    }
    .name {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
    kbd {
      display: none;
    }
  }
</style>
