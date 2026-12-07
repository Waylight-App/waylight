import { WIZARD_FINISHED } from '../domain/stage';

/** The stored onboarding state of the account. */
export interface OnboardingStatus {
  completed: boolean;
  /** The wizard step the account stopped at; empty before it started. */
  step: string;
}

/** Output port: onboarding backend. */
export interface OnboardingGateway {
  status(): Promise<OnboardingStatus>;
  setCompleted(completed: boolean): Promise<void>;
  /**
   * Stores the wizard step and makes the tour pending; with sampleLanguage
   * the untouched sample data follows that language first (#925).
   */
  setStep(step: string, sampleLanguage?: string): Promise<void>;
}

/** Application logic of the onboarding: the wizard, then the guided tour. */
export class OnboardingUseCases {
  constructor(private readonly gateway: OnboardingGateway) {}

  /** The stored state; the shell decides from it what to show. */
  status(): Promise<OnboardingStatus> {
    return this.gateway.status();
  }

  /** Remembers the wizard step, so a reload continues there. */
  saveStep(step: string): Promise<void> {
    return this.gateway.setStep(step);
  }

  /**
   * The wizard is finished or skipped; the tour is next. The sample data
   * takes the language the wizard ended in (#925).
   */
  finishWizard(language: string): Promise<void> {
    return this.gateway.setStep(WIZARD_FINISHED, language);
  }

  /** Marks the tour as done (finished or skipped). */
  finish(): Promise<void> {
    return this.gateway.setCompleted(true);
  }

  /** Makes the tour appear again, without the wizard. */
  restart(): Promise<void> {
    return this.gateway.setStep(WIZARD_FINISHED);
  }
}
