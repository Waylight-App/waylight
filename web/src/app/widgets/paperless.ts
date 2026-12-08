import { t } from '../../shared/i18n';
import { choicesOf, lazy, type WidgetDefinition } from '../widgetKit';

/** The Paperless-ngx widget. */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'paperless',
      category: 'server',
      keywords: ['paperless', 'documents', 'inbox', 'dokumente', 'posteingang', 'scan'],
      get title() {
        return t('widget.paperless.title');
      },
      get description() {
        return t('widget.paperless.description');
      },
      defaultSize: { w: 4, h: 6 },
    },
    icon: 'archive',
    view: lazy(
      () => import('../../features/paperless/ui/PaperlessWidget.svelte'),
      (config, c) => ({ config, paperless: c.paperless }),
      'paperless',
    ),
    settings: lazy(
      () => import('../../features/paperless/ui/PaperlessWidgetSettings.svelte'),
      (config, c) => ({ config, connections: choicesOf(c) }),
    ),
  },
];
