import type { SeenStore } from '../../usecase/promptUseCases';

/**
 * Seen prompts are kept in this browser, per account (#1107): the state is a
 * convenience, not account data, so a server table would not pay off. In a
 * browser that blocks storage the prompts come back on every visit.
 */
const KEY_PREFIX = 'waylight.prompts.seen.';

type Storage = Pick<globalThis.Storage, 'getItem' | 'setItem'>;

/** SeenStore backed by localStorage. */
export class LocalSeenStore implements SeenStore {
  constructor(private readonly storage?: Storage) {}

  load(account: string): ReadonlySet<string> {
    try {
      // Reading localStorage itself throws where site data is blocked.
      const raw: unknown = JSON.parse(
        (this.storage ?? globalThis.localStorage)?.getItem(KEY_PREFIX + account) ?? '[]',
      );
      return new Set(Array.isArray(raw) ? raw.filter((x): x is string => typeof x === 'string') : []);
    } catch {
      return new Set();
    }
  }

  add(account: string, promptId: string): void {
    const next = [...new Set([...this.load(account), promptId])];
    try {
      (this.storage ?? globalThis.localStorage)?.setItem(KEY_PREFIX + account, JSON.stringify(next));
    } catch {
      // Private windows may refuse storage; the prompt then returns next visit.
    }
  }
}
