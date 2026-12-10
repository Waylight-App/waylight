<script lang="ts">
  import { t } from '../../../shared/i18n';
  import { errorMessage } from '../../../shared/api-client/http';
  import Modal from '../../../shared/ui/Modal.svelte';
  import type { BookmarksUseCases } from '../usecase/bookmarksUseCases';
  import { scaleIcon } from './iconImage';

  /** Props of the dialog that adds a link from the quick links widget (#1055). */
  interface Props {
    bookmarks: BookmarksUseCases;
    /** Puts the saved bookmark into the widget. */
    onadded: (id: string) => Promise<void>;
    onclose: () => void;
  }
  let { bookmarks, onadded, onclose }: Props = $props();

  let title = $state('');
  let url = $state('');
  let files = $state<FileList>();
  let error = $state('');
  let busy = $state(false);
  // Kept after a failed step, so saving again does not create a second bookmark.
  let savedId: string | undefined;

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      const file = files?.[0];
      // An unreadable image is reported before anything is saved.
      const icon = file
        ? await scaleIcon(file).catch(() => Promise.reject(new Error(t('quicklinks.icon_unreadable'))))
        : undefined;
      const input = { title, url, description: '', tags: [], folderId: '' };
      savedId = (await bookmarks.save(input, savedId)).id;
      if (icon) await bookmarks.setIcon(savedId, icon);
      await onadded(savedId);
      onclose();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={t('quicklinks.add_title')} {onclose}>
  <form onsubmit={submit}>
    <label class="field">
      <span>{t('quicklinks.name')}</span><input class="input" bind:value={title} required maxlength="200" />
    </label>
    <label class="field">
      <span>{t('quicklinks.address')}</span><input
        class="input"
        bind:value={url}
        required
        placeholder="https://…"
      />
    </label>
    {#if bookmarks.canSetIcon}
      <label class="field">
        <span>{t('quicklinks.icon')}</span><input
          class="input"
          type="file"
          accept="image/png,image/jpeg,image/webp,image/gif,image/x-icon,.ico"
          bind:files
        />
      </label>
    {/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <p class="actions">
      <button class="btn" type="button" onclick={onclose}>{t('quicklinks.cancel')}</button>
      <button class="btn btn-primary" type="submit" disabled={busy}>{t('quicklinks.save')}</button>
    </p>
  </form>
</Modal>

<style>
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
