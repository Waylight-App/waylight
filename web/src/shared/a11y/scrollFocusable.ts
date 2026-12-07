/**
 * Svelte action that makes a scrolling box reachable with the keyboard: while
 * its content overflows, the box is a named, focusable region, so arrow keys
 * scroll it (WCAG 2.1.1). A box whose content fits adds no tab stop.
 */
export function scrollFocusable(node: HTMLElement, label: string) {
  let name = label;
  // A box that is already named (e.g. a labelled list) keeps its own role and name.
  const named = node.hasAttribute('aria-label');
  const update = () => {
    const overflows = node.scrollHeight > node.clientHeight || node.scrollWidth > node.clientWidth;
    if (overflows) {
      node.tabIndex = 0;
      // Without a name of its own or given, a region would be announced empty.
      if (named || name === '') return;
      node.setAttribute('role', 'region');
      node.setAttribute('aria-label', name);
    } else {
      node.removeAttribute('tabindex');
      if (named) return;
      node.removeAttribute('role');
      node.removeAttribute('aria-label');
    }
  };
  // Content changes its size without the box changing its own, so the children are observed too.
  const resize = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(update);
  const observeChildren = () => {
    if (!resize) return;
    resize.disconnect();
    resize.observe(node);
    for (const child of Array.from(node.children)) resize.observe(child);
  };
  const mutation =
    typeof MutationObserver === 'undefined'
      ? undefined
      : new MutationObserver(() => {
          observeChildren();
          update();
        });
  mutation?.observe(node, { childList: true });
  observeChildren();
  update();
  return {
    update(next: string) {
      name = next;
      update();
    },
    destroy() {
      resize?.disconnect();
      mutation?.disconnect();
    },
  };
}
