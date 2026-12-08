<script lang="ts">
  import type { ChoiceLoader } from '../../../shared/connection/connection';
  import ConnectionSelect from '../../../shared/connection/ConnectionSelect.svelte';
  import { t } from '../../../shared/i18n';
  import { downloadClients, parseWidgetConfig } from '../domain/downloads';

  /** Props of the download widget settings: which connections to show. */
  interface Props {
    config: Record<string, unknown>;
    onsave: (config: Record<string, unknown>) => Promise<void>;
    connections: ChoiceLoader;
  }
  let { config, onsave, connections }: Props = $props();
  // svelte-ignore state_referenced_locally
  let form = $state(parseWidgetConfig(config));
</script>

<form
  onsubmit={(e) => {
    e.preventDefault();
    onsave({ ...config, connectionIds: form.connectionIds });
  }}
>
  <ConnectionSelect
    services={[...downloadClients]}
    load={connections}
    bind:values={form.connectionIds}
    always
  />
  <p><button class="btn btn-primary" type="submit">{t('common.save')}</button></p>
</form>
