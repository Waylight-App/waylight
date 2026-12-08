import { t } from '../../../shared/i18n';
import type { SetupDescriptor } from '../../../shared/setup/setup';
import { type ProxyKind, proxies, proxyName } from '../domain/reverseProxy';
import type { ReverseProxyUseCases } from '../usecase/reverseProxyUseCases';

/** The setup assistant of the reverse proxy widget (#966), as data. */
export function reverseProxySetup(reverseProxy: ReverseProxyUseCases): SetupDescriptor {
  return {
    service: 'Traefik / Nginx Proxy Manager',
    fields: [
      {
        key: 'proxy',
        hint: 'setup.hint_choice',
        label: 'reverseproxy.proxy',
        stage: 'address',
        type: 'choice',
        options: proxies.map((p) => ({ value: p, label: proxyName(p) })),
      },
      {
        key: 'url',
        label: 'setup.address',
        stage: 'address',
        type: 'url',
        placeholder: 'http://proxy.example.lan:8080',
      },
      {
        key: 'username',
        label: 'reverseproxy.username',
        hint: 'reverseproxy.username_hint',
        stage: 'credential',
        type: 'text',
        optional: true,
        autocomplete: 'off',
      },
      {
        key: 'password',
        label: 'reverseproxy.password',
        stage: 'credential',
        type: 'password',
        optional: true,
      },
    ],
    steps: ['reverseproxy.setup_step_traefik', 'reverseproxy.setup_step_nginxproxymanager'],
    async check(values) {
      const overview = await reverseProxy.connect({
        proxy: (values['proxy'] ?? 'traefik') as ProxyKind,
        url: values['url'] ?? '',
        username: values['username'] ?? '',
        password: values['password'] ?? '',
      });
      return { lines: [t('reverseproxy.setup_found', { count: overview.total })] };
    },
  };
}
