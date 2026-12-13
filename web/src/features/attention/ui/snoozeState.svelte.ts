import { snoozeUntilMorning, type Snooze, type SnoozeSubject } from '../domain/snooze';
import type { SnoozeUseCases } from '../usecase/snoozeUseCases';

/**
 * The snoozes of the attention line as reactive state (#1104). The line
 * reads items; a snooze shows at once and is sent to the server, which
 * keeps it per account so every device hides the same entries.
 */
export class SnoozeState {
  items = $state<Snooze[]>([]);
  error = $state('');
  #uc: SnoozeUseCases | null = null;

  /** Connects the state to the server; without it every call is a no-op. */
  attach(uc: SnoozeUseCases | null): void {
    this.#uc = uc;
    if (!uc) this.items = [];
  }

  /** Loads the snoozes that have not ended. */
  async refresh(): Promise<void> {
    const uc = this.#uc;
    if (!uc) return;
    try {
      this.items = await uc.list();
      this.error = '';
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err);
    }
  }

  /** Hides an entry until the next morning; takes the snooze back when the server refuses it. */
  async snooze(entry: SnoozeSubject, now: Date): Promise<void> {
    const uc = this.#uc;
    if (!uc) return;
    const next = snoozeUntilMorning(entry, now);
    const before = this.items;
    this.items = [...before.filter((s) => s.entryId !== next.entryId), next];
    try {
      await uc.set(next);
      this.error = '';
    } catch (err) {
      this.items = before;
      this.error = err instanceof Error ? err.message : String(err);
    }
  }
}
