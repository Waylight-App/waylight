import { t } from '../../../shared/i18n';
import type { SetupDescriptor } from '../../../shared/setup/setup';
import { type DownloadClient, clientName, downloadClients } from '../domain/downloads';
import type { DownloadsUseCases } from '../usecase/downloadsUseCases';

/** The setup assistant of the downloads widget (#964), as data. */
export function downloadsSetup(downloads: DownloadsUseCases): SetupDescriptor {
  return {
    service: 'qBittorrent / SABnzbd',
    fields: [
      {
        key: 'client',
        hint: 'setup.hint_choice',
        label: 'downloads.client',
        stage: 'address',
        type: 'choice',
        options: downloadClients.map((c) => ({ value: c, label: clientName(c) })),
      },
      {
        key: 'url',
        label: 'setup.address',
        stage: 'address',
        type: 'url',
        placeholder: 'http://downloads.example.lan:8080',
      },
      {
        key: 'username',
        label: 'downloads.username',
        hint: 'downloads.username_hint',
        stage: 'credential',
        type: 'text',
        optional: true,
        autocomplete: 'off',
      },
      { key: 'secret', label: 'downloads.secret', stage: 'credential', type: 'password' },
    ],
    steps: ['downloads.setup_step_qbittorrent', 'downloads.setup_step_sabnzbd'],
    credentialPage: (address, values) =>
      address && values['client'] === 'sabnzbd' ? `${address}/config/general/` : null,
    async check(values) {
      const queue = await downloads.connect({
        client: (values['client'] ?? 'qbittorrent') as DownloadClient,
        url: values['url'] ?? '',
        username: values['username'] ?? '',
        secret: values['secret'] ?? '',
      });
      return { lines: [t('downloads.setup_found', { count: queue.total })] };
    },
  };
}
