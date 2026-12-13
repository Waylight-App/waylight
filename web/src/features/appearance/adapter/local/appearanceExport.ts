import { EXPORT_OWNER, type ExportTables } from '../../../../shared/local/exportRows';
import { defaultQuietHours } from '../../../../shared/theme/quiet';
import type { Appearance } from '../../domain/appearance';

/**
 * The appearance as a row of appearance_settings (migrations of
 * internal/modules/appearance, per account since 0008). Uploaded pictures
 * and themes only exist on a server, so their tables stay empty.
 */
export function appearanceExport(a: Appearance): ExportTables {
  return {
    appearance_settings: [
      {
        account_id: EXPORT_OWNER,
        theme: a.theme,
        accent_color: a.accentColor,
        background_image: a.backgroundImage,
        custom_css: a.customCss,
        language: a.language,
        greeting_name: a.greetingName,
        greeting_moment: a.greetingMoment ? 1 : 0,
        launcher: a.launcher,
        profile: a.profile,
        text_size: a.textSize ?? 'normal',
        high_contrast: a.highContrast ? 1 : 0,
        simple_view: a.simpleView ? 1 : 0,
        quiet_enabled: a.quietHours?.enabled ? 1 : 0,
        quiet_start: a.quietHours?.start ?? defaultQuietHours.start,
        quiet_end: a.quietHours?.end ?? defaultQuietHours.end,
      },
    ],
  };
}
