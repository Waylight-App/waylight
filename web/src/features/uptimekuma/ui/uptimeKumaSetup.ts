import { t } from '../../../shared/i18n';
import type { SetupDescriptor } from '../../../shared/setup/setup';
import type { UptimeKumaUseCases } from '../usecase/uptimeKumaUseCases';

/** The setup assistant of the Uptime Kuma widget (#965), as data. */
export function uptimeKumaSetup(kuma: UptimeKumaUseCases): SetupDescriptor {
  return {
    service: 'Uptime Kuma',
    fields: [
      {
        key: 'url',
        label: 'setup.address',
        stage: 'address',
        type: 'url',
        placeholder: 'http://status.example.lan:3001',
      },
      { key: 'apiKey', label: 'uptimekuma.api_key', stage: 'credential', type: 'password' },
    ],
    steps: ['uptimekuma.setup_step'],
    credentialPage: (address) => (address ? `${address}/settings/api-keys` : null),
    async check(values) {
      const overview = await kuma.connect({ url: values['url'] ?? '', apiKey: values['apiKey'] ?? '' });
      return { lines: [t('uptimekuma.setup_found', { count: overview.total })] };
    },
  };
}
