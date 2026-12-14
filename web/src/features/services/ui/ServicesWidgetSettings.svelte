<script lang="ts">
  import { t } from '../../../shared/i18n';
  import { parseServicesConfig, type ServicesView } from '../domain/networkMap';

  /** Props of the services widget settings. */
  interface Props {
    config: Record<string, unknown>;
  }
  let { config, onsave }: Props & { onsave: (config: Record<string, unknown>) => Promise<void> } = $props();
  // svelte-ignore state_referenced_locally
  let view = $state<ServicesView>(parseServicesConfig(config).view);
</script>

<form
  onsubmit={(e) => {
    e.preventDefault();
    onsave({ ...config, view });
  }}
>
  <fieldset>
    <legend>{t('services.view')}</legend>
    <label><input type="radio" bind:group={view} value="list" /> {t('services.view_list')}</label>
    <label><input type="radio" bind:group={view} value="map" /> {t('services.view_map')}</label>
  </fieldset>
  <p class="muted small">{t('services.view_hint')}</p>
  <p><button class="btn btn-primary" type="submit">{t('todos.save')}</button></p>
</form>
