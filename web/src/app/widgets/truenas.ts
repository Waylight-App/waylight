import { t } from '../../shared/i18n';
import { choicesOf, lazy, type WidgetDefinition } from '../widgetKit';

/** The TrueNAS widget. */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'truenas',
      category: 'server',
      keywords: ['truenas', 'nas', 'zfs', 'pool', 'storage', 'speicher'],
      get title() {
        return t('widget.truenas.title');
      },
      get description() {
        return t('widget.truenas.description');
      },
      defaultSize: { w: 4, h: 6 },
    },
    icon: 'disk',
    view: lazy(
      () => import('../../features/truenas/ui/TrueNasWidget.svelte'),
      (config, c) => ({ config, trueNas: c.truenas }),
      'truenas',
    ),
    settings: lazy(
      () => import('../../features/truenas/ui/TrueNasWidgetSettings.svelte'),
      (config, c) => ({ config, connections: choicesOf(c) }),
    ),
  },
];
