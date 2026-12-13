/** Number of dots in a completion burst. */
export const BURST_DOTS = 4;
const DOT_SIZE_PX = 6;
const BURST_DISTANCE_PX = 18;
const BURST_DURATION_MS = 420;

/** One dot's end position, spread evenly on a circle around the origin. */
export function burstOffsets(count: number = BURST_DOTS, distance: number = BURST_DISTANCE_PX) {
  return Array.from({ length: count }, (_, i) => {
    const angle = (2 * Math.PI * i) / count + Math.PI / 4;
    return { x: Math.round(Math.cos(angle) * distance), y: Math.round(Math.sin(angle) * distance) };
  });
}

/** Tells whether the user asked the system for less motion. */
export function reducedMotion(): boolean {
  return typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/**
 * Plays a short burst of accent-colored dots from the center of an element,
 * for example a checkbox that was just ticked. Does nothing when the user
 * prefers reduced motion or the browser cannot animate.
 */
export function playBurst(
  origin: HTMLElement,
  reduced: boolean = reducedMotion(),
  doc: Document = document,
): void {
  if (reduced) return;
  const box = origin.getBoundingClientRect();
  const host = doc.body;
  for (const { x, y } of burstOffsets()) {
    const dot = doc.createElement('span');
    dot.setAttribute('aria-hidden', 'true');
    Object.assign(dot.style, {
      position: 'fixed',
      left: `${box.left + box.width / 2 - DOT_SIZE_PX / 2}px`,
      top: `${box.top + box.height / 2 - DOT_SIZE_PX / 2}px`,
      width: `${DOT_SIZE_PX}px`,
      height: `${DOT_SIZE_PX}px`,
      borderRadius: '50%',
      background: 'var(--color-accent)',
      pointerEvents: 'none',
      zIndex: '1000',
    });
    host.append(dot);
    const run = dot.animate?.(
      [
        { transform: 'translate(0, 0) scale(1)', opacity: 1 },
        { transform: `translate(${x}px, ${y}px) scale(0.4)`, opacity: 0 },
      ],
      { duration: BURST_DURATION_MS, easing: 'ease-out' },
    );
    if (run) run.onfinish = () => dot.remove();
    else dot.remove();
  }
}
