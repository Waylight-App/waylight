import { describe, expect, it } from 'vitest';
import { scrollFocusable } from './scrollFocusable';

/** The part of an element the action touches; the tests run without a DOM. */
function box(scrollHeight: number, clientHeight: number, label?: string): HTMLElement {
  const attrs = new Map<string, string>(label ? [['aria-label', label]] : []);
  const el = {
    scrollHeight,
    clientHeight,
    scrollWidth: 100,
    clientWidth: 100,
    children: [],
    hasAttribute: (k: string) => attrs.has(k),
    getAttribute: (k: string) => attrs.get(k) ?? null,
    setAttribute: (k: string, v: string) => attrs.set(k, v),
    removeAttribute: (k: string) => attrs.delete(k),
    get tabIndex() {
      return Number(attrs.get('tabindex') ?? -1);
    },
    set tabIndex(v: number) {
      attrs.set('tabindex', String(v));
    },
  };
  return el as unknown as HTMLElement;
}

describe('scrollFocusable', () => {
  it('makes an overflowing box a named, focusable region', () => {
    const el = box(400, 200);
    scrollFocusable(el, 'Notes');
    expect(el.tabIndex).toBe(0);
    expect(el.getAttribute('role')).toBe('region');
    expect(el.getAttribute('aria-label')).toBe('Notes');
  });

  it('adds no tab stop while the content fits', () => {
    const el = box(200, 200);
    scrollFocusable(el, 'Notes');
    expect(el.hasAttribute('tabindex')).toBe(false);
    expect(el.hasAttribute('role')).toBe(false);
  });

  it('keeps the name of an already labelled box', () => {
    const el = box(400, 200, 'Next hours');
    scrollFocusable(el, 'Weather');
    expect(el.tabIndex).toBe(0);
    expect(el.getAttribute('aria-label')).toBe('Next hours');
    expect(el.hasAttribute('role')).toBe(false);
  });

  it('stays a focusable box without a name to give', () => {
    const el = box(400, 200);
    scrollFocusable(el, '');
    expect(el.tabIndex).toBe(0);
    expect(el.hasAttribute('role')).toBe(false);
    expect(el.hasAttribute('aria-label')).toBe(false);
  });
});
