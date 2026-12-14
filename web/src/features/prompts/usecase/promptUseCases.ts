import type { Prompt, PromptTrigger, PromptValue } from '../../../shared/prompts/prompt';
import { nextPrompt } from '../domain/prompts';

/** Output port: which prompts an account has already seen. */
export interface SeenStore {
  load(account: string): ReadonlySet<string>;
  add(account: string, promptId: string): void;
}

/** Application logic of the first-use prompts (#1107). */
export class PromptUseCases {
  private readonly prompts: Prompt[] = [];

  /** The account is read when asked, since it is only known after sign-in. */
  constructor(
    private readonly store: SeenStore,
    private readonly account: () => string,
  ) {}

  /** Adds a prompt; registering an id twice keeps the first. */
  register(prompt: Prompt): void {
    if (!this.prompts.some((p) => p.id === prompt.id)) this.prompts.push(prompt);
  }

  /** The prompt to show after an action, or undefined when there is none. */
  next(trigger: PromptTrigger): Prompt | undefined {
    return nextPrompt(this.prompts, trigger, this.store.load(this.account()));
  }

  /** Applies the answers; the prompt counts as seen only when that worked. */
  async answer(prompt: Prompt, answers: Record<string, PromptValue>): Promise<void> {
    await prompt.apply(answers);
    this.store.add(this.account(), prompt.id);
  }

  /** The user skipped the prompt; it does not come back. */
  skip(prompt: Prompt): void {
    this.store.add(this.account(), prompt.id);
  }
}
