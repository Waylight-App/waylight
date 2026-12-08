import { t } from '../../shared/i18n';
import { choicesOf, lazy, type WidgetDefinition } from '../widgetKit';

/** The Uptime Kuma widget. */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'uptimekuma',
      category: 'server',
      keywords: ['uptime', 'kuma', 'monitor', 'status', 'monitoring'],
      get title() {
        return t('widget.uptimekuma.title');
      },
      get description() {
        return t('widget.uptimekuma.description');
      },
      defaultSize: { w: 4, h: 6 },
    },
    icon: 'activity',
    view: lazy(
      () => import('../../features/uptimekuma/ui/UptimeKumaWidget.svelte'),
      (config, c) => ({ config, uptimeKuma: c.uptimekuma }),
      'uptimekuma',
    ),
    settings: lazy(
      () => import('../../features/uptimekuma/ui/UptimeKumaWidgetSettings.svelte'),
      (config, c) => ({ config, connections: choicesOf(c) }),
    ),
  },
];
