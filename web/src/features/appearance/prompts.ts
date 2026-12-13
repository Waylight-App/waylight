import type { Prompt } from '../../shared/prompts/prompt';
import { defaultQuietHours, type QuietHours } from '../../shared/theme/quiet';

/** What the quiet-mode prompt needs from the app. */
export interface QuietModePromptDeps {
  /** The account's current window; undefined before the appearance has loaded. */
  current: () => QuietHours | undefined;
  /** Saves the window; rejects when the server refuses it. */
  save: (quiet: QuietHours) => Promise<void>;
  /** False where the setting is not offered, such as for guests. */
  available: () => boolean;
}

const QUIET_OPTION = 'enabled';

/**
 * Asks about the quiet mode (#1106) the first time the user edits the
 * dashboard (#1107). Only the switch is asked; the times keep their
 * stored or default values and are edited in the appearance settings.
 */
export function quietModePrompt(deps: QuietModePromptDeps): Prompt {
  return {
    id: 'quiet-mode',
    trigger: 'edit-mode',
    title: 'appearance.prompt_quiet_title',
    body: 'appearance.prompt_quiet_body',
    available: deps.available,
    options: () => [
      {
        kind: 'toggle',
        id: QUIET_OPTION,
        label: 'appearance.quiet_mode_on',
        value: deps.current()?.enabled ?? false,
      },
    ],
    apply: (answers) =>
      deps.save({ ...(deps.current() ?? defaultQuietHours), enabled: answers[QUIET_OPTION] === true }),
  };
}
