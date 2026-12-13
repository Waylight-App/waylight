import { describe, expect, it, vi } from 'vitest';
import { BURST_DOTS, burstOffsets, playBurst } from './burst';

function fakeDocument() {
  const dots: { animate: ReturnType<typeof vi.fn>; style: Record<string, string>; remove: () => void }[] = [];
  const doc = {
    body: { append: vi.fn() },
    createElement: () => {
      const dot = { animate: vi.fn(() => ({})), style: {}, setAttribute: vi.fn(), remove: vi.fn() };
      dots.push(dot);
      return dot;
    },
  };
  return { doc: doc as unknown as Document, dots };
}

const origin = { getBoundingClientRect: () => ({ left: 10, top: 20, width: 16, height: 16 }) } as HTMLElement;

describe('burstOffsets', () => {
  it('spreads the dots evenly around the origin', () => {
    const offsets = burstOffsets(4, 10);
    expect(offsets).toHaveLength(4);
    expect(new Set(offsets.map((o) => `${o.x},${o.y}`)).size).toBe(4);
    for (const o of offsets) expect(Math.round(Math.hypot(o.x, o.y))).toBe(10);
  });
});

describe('playBurst', () => {
  it('adds nothing when reduced motion is requested', () => {
    const { doc, dots } = fakeDocument();
    playBurst(origin, true, doc);
    expect(dots).toHaveLength(0);
  });

  it('adds and animates one dot per offset otherwise', () => {
    const { doc, dots } = fakeDocument();
    playBurst(origin, false, doc);
    expect(dots).toHaveLength(BURST_DOTS);
    for (const d of dots) expect(d.animate).toHaveBeenCalledOnce();
  });
});
