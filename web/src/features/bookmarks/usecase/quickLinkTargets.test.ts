import { describe, expect, it, vi } from 'vitest';
import { QuickLinkTargets } from './quickLinkTargets';

describe('QuickLinkTargets', () => {
  it('opens the link at an index and reports when there is none', () => {
    const open = vi.fn();
    const targets = new QuickLinkTargets(open);
    expect(targets.openAt(0)).toBe(false);
    targets.set(Symbol('a'), ['https://a.example', '', 'https://c.example']);
    expect(targets.openAt(2)).toBe(true);
    expect(open).toHaveBeenCalledWith('https://c.example');
    expect(targets.openAt(1)).toBe(false);
    expect(targets.openAt(5)).toBe(false);
  });

  it('gives the digits to the first widget and passes them on when it goes', () => {
    const open = vi.fn();
    const targets = new QuickLinkTargets(open);
    const first = Symbol('first');
    const removeFirst = targets.set(first, ['https://first.example']);
    targets.set(Symbol('second'), ['https://second.example']);
    targets.openAt(0);
    expect(open).toHaveBeenLastCalledWith('https://first.example');
    removeFirst();
    targets.openAt(0);
    expect(open).toHaveBeenLastCalledWith('https://second.example');
  });

  it('keeps only the first nine links', () => {
    const open = vi.fn();
    const targets = new QuickLinkTargets(open);
    targets.set(
      Symbol('a'),
      Array.from({ length: 12 }, (_, i) => `https://${i}.example`),
    );
    expect(targets.openAt(9)).toBe(false);
  });
});
