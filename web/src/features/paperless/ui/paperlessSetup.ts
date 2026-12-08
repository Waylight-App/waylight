import { t } from '../../../shared/i18n';
import type { SetupDescriptor } from '../../../shared/setup/setup';
import type { PaperlessUseCases } from '../usecase/paperlessUseCases';

/** The setup assistant of the Paperless-ngx widget (#969), as data. */
export function paperlessSetup(paperless: PaperlessUseCases): SetupDescriptor {
  return {
    service: 'Paperless-ngx',
    fields: [
      {
        key: 'url',
        label: 'setup.address',
        hint: 'paperless.url_hint',
        stage: 'address',
        type: 'url',
        placeholder: 'http://paperless.example.lan:8000',
      },
      { key: 'token', label: 'paperless.token', stage: 'credential', type: 'password' },
    ],
    steps: ['paperless.setup_step_user', 'paperless.setup_step_profile', 'paperless.setup_step_token'],
    async check(values) {
      const inbox = await paperless.connect({ url: values['url'] ?? '', token: values['token'] ?? '' });
      return { lines: [t('paperless.setup_found', { count: inbox.count })] };
    },
  };
}
