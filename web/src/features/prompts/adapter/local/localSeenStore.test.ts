import { describe, expect, it } from 'vitest';
import { LocalSeenStore } from './localSeenStore';

function fakeStorage(initial: Record<string, string> = {}) {
  const data = new Map(Object.entries(initial));
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => void data.set(k, v),
  };
}

describe('LocalSeenStore', () => {
  it('keeps seen prompts per account', () => {
    const store = new LocalSeenStore(fakeStorage());
    store.add('anna', 'quiet-mode');
    store.add('anna', 'quiet-mode');
    expect([...store.load('anna')]).toEqual(['quiet-mode']);
    expect(store.load('ben').size).toBe(0);
  });

  it('ignores damaged data', () => {
    expect(new LocalSeenStore(fakeStorage({ 'waylight.prompts.seen.anna': '{' })).load('anna').size).toBe(0);
    expect(new LocalSeenStore(fakeStorage({ 'waylight.prompts.seen.anna': '[1,"a"]' })).load('anna')).toEqual(
      new Set(['a']),
    );
  });

  it('survives storage that refuses to write', () => {
    const store = new LocalSeenStore({
      getItem: () => null,
      setItem: () => {
        throw new Error('quota');
      },
    });
    expect(() => store.add('anna', 'quiet-mode')).not.toThrow();
  });
});
