import type { MessageKey } from '../i18n';

/** Actions after which a prompt may appear (#1107). */
export type PromptTrigger = 'edit-mode';

/** The value of one option in a prompt. */
export type PromptValue = boolean | string;

/** One entry of a choice option. */
export interface PromptChoice {
  value: string;
  label: MessageKey;
}

/** An option of a prompt with its current value, so it shows what is set now. */
export type PromptOption =
  | { kind: 'toggle'; id: string; label: MessageKey; value: boolean }
  | { kind: 'choice'; id: string; label: MessageKey; value: string; choices: PromptChoice[] };

/**
 * A question a feature asks the first time the user does something it
 * cares about (#1107). Features declare prompts with this type and know
 * nothing about each other; the app registers them.
 */
export interface Prompt {
  /** Stable id; the account's seen state is kept per id, so never reuse one. */
  id: string;
  trigger: PromptTrigger;
  /** The texts live in the declaring feature's catalogues (EN and DE). */
  title: MessageKey;
  body: MessageKey;
  /** False where the question makes no sense (module off, read-only session). */
  available: () => boolean;
  /** The options with their values at the moment the prompt opens. */
  options: () => PromptOption[];
  /** Stores the answers; rejects with an error whose message the dialog shows. */
  apply: (answers: Record<string, PromptValue>) => Promise<void>;
}
