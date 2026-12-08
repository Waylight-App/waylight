import { t } from '../../shared/i18n';
import { choicesOf, lazy, type WidgetDefinition } from '../widgetKit';

/** The reverse proxy widget. */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'reverseproxy',
      category: 'server',
      keywords: ['traefik', 'nginx', 'proxy', 'certificate', 'zertifikat'],
      get title() {
        return t('widget.reverseproxy.title');
      },
      get description() {
        return t('widget.reverseproxy.description');
      },
      defaultSize: { w: 4, h: 6 },
    },
    icon: 'router',
    view: lazy(
      () => import('../../features/reverseproxy/ui/ReverseProxyWidget.svelte'),
      (config, c) => ({ config, reverseProxy: c.reverseproxy }),
      'reverseproxy',
    ),
    settings: lazy(
      () => import('../../features/reverseproxy/ui/ReverseProxyWidgetSettings.svelte'),
      (config, c) => ({ config, connections: choicesOf(c) }),
    ),
  },
];
