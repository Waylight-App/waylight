import { t } from '../../../shared/i18n';
import type { SetupDescriptor } from '../../../shared/setup/setup';
import type { TrueNasUseCases } from '../usecase/trueNasUseCases';

/** The setup assistant of the TrueNAS widget (#967), as data. */
export function trueNasSetup(trueNas: TrueNasUseCases): SetupDescriptor {
  return {
    service: 'TrueNAS',
    fields: [
      {
        key: 'url',
        label: 'setup.address',
        hint: 'truenas.url_hint',
        stage: 'address',
        type: 'url',
        placeholder: 'https://nas.example.lan',
      },
      {
        key: 'username',
        label: 'truenas.username',
        hint: 'truenas.username_hint',
        stage: 'credential',
        type: 'text',
        autocomplete: 'off',
      },
      { key: 'apiKey', label: 'truenas.api_key', stage: 'credential', type: 'password' },
      {
        key: 'fingerprint',
        label: 'truenas.fingerprint',
        hint: 'truenas.fingerprint_hint',
        stage: 'credential',
        type: 'text',
        optional: true,
        autocomplete: 'off',
      },
    ],
    steps: ['truenas.setup_step_user', 'truenas.setup_step_key'],
    async check(values) {
      const overview = await trueNas.connect({
        url: values['url'] ?? '',
        username: values['username'] ?? '',
        apiKey: values['apiKey'] ?? '',
        fingerprint: values['fingerprint'] ?? '',
      });
      return { lines: [t('truenas.setup_found', { count: overview.poolTotal })] };
    },
  };
}
