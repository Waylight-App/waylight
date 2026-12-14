import type { Prompt, PromptOption, PromptTrigger, PromptValue } from '../../../shared/prompts/prompt';

/** The first registered prompt for a trigger that this account has not seen and that applies. */
export function nextPrompt(
  prompts: readonly Prompt[],
  trigger: PromptTrigger,
  seen: ReadonlySet<string>,
): Prompt | undefined {
  return prompts.find((p) => p.trigger === trigger && !seen.has(p.id) && p.available());
}

/** The answers a prompt starts with: the current value of each option. */
export function initialAnswers(options: readonly PromptOption[]): Record<string, PromptValue> {
  return Object.fromEntries(options.map((o) => [o.id, o.value]));
}
