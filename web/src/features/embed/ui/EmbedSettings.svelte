<script lang="ts">
  import { t } from '../../../shared/i18n';
  import { checkAddress, MAX_URL, parseEmbedConfig } from '../domain/embed';

  /** Props of the embed widget settings (#990). */
  interface Props {
    config: Record<string, unknown>;
    onsave: (config: Record<string, unknown>) => Promise<void>;
  }
  let { config, onsave }: Props = $props();

  // svelte-ignore state_referenced_locally
  let form = $state(parseEmbedConfig(config));
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const address = checkAddress(form.url, location.host);
    if ('problem' in address) {
      error = t(`embed.problem_${address.problem}`);
      return;
    }
    error = '';
    await onsave({ ...config, url: address.url, title: form.title.trim() });
  }
</script>

<form onsubmit={submit}>
  <label class="field">
    <span>{t('embed.address')}</span>
    <input
      class="input"
      type="url"
      required
      maxlength={MAX_URL}
      placeholder="https://"
      bind:value={form.url}
    />
  </label>
  <label class="field">
    <span>{t('embed.title')}</span>
    <input class="input" type="text" maxlength="60" bind:value={form.title} />
  </label>
  <p class="muted">{t('embed.hint')}</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <p><button class="btn btn-primary" type="submit">{t('common.save')}</button></p>
</form>
