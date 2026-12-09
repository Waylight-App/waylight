import { t } from '../../../shared/i18n';
import type { SetupDescriptor } from '../../../shared/setup/setup';
import type { PortainerUseCases } from '../usecase/portainerUseCases';

/** The setup assistant of the Portainer widget (#968), as data. */
export function portainerSetup(portainer: PortainerUseCases): SetupDescriptor {
  return {
    service: 'Portainer',
    fields: [
      {
        key: 'url',
        label: 'setup.address',
        hint: 'portainer.url_hint',
        stage: 'address',
        type: 'url',
        placeholder: 'https://portainer.example.lan:9443',
      },
      { key: 'token', label: 'portainer.token', stage: 'credential', type: 'password' },
      {
        key: 'fingerprint',
        label: 'portainer.fingerprint',
        hint: 'portainer.fingerprint_hint',
        stage: 'credential',
        type: 'text',
        optional: true,
        autocomplete: 'off',
      },
    ],
    steps: ['portainer.setup_step_account', 'portainer.setup_step_token'],
    async check(values) {
      const overview = await portainer.connect({
        url: values['url'] ?? '',
        token: values['token'] ?? '',
        fingerprint: values['fingerprint'] ?? '',
      });
      const count = overview.environments.length + overview.omittedEnvironments;
      return { lines: [t('portainer.setup_found', { count })] };
    },
  };
}
