import { t } from '../../shared/i18n';
import { choicesOf, lazy, type WidgetDefinition } from '../widgetKit';

/** The Portainer widget. */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'portainer',
      category: 'server',
      keywords: ['portainer', 'docker', 'container', 'environment', 'umgebung'],
      get title() {
        return t('widget.portainer.title');
      },
      get description() {
        return t('widget.portainer.description');
      },
      defaultSize: { w: 4, h: 6 },
    },
    icon: 'box',
    view: lazy(
      () => import('../../features/portainer/ui/PortainerWidget.svelte'),
      (config, c) => ({ config, portainer: c.portainer }),
      'portainer',
    ),
    settings: lazy(
      () => import('../../features/portainer/ui/PortainerWidgetSettings.svelte'),
      (config, c) => ({ config, connections: choicesOf(c) }),
    ),
  },
];
