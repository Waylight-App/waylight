import { specialScene, type SpecialSceneName } from './background';

/**
 * The animated scene behind the page (#1119). The global background and the
 * background of the open tab are set from different places; a tab's own
 * background wins, like the CSS variables of base.css.
 */
const chosen = $state<{ global: string; tab: string }>({ global: '', tab: '' });

export const sceneChoice = {
  setGlobal(value: string): void {
    chosen.global = value;
  },
  setTab(value: string): void {
    chosen.tab = value;
  },
  /** The scene to draw, or undefined when the page shows a CSS background. */
  get active(): SpecialSceneName | undefined {
    return specialScene(chosen.tab || chosen.global);
  },
};
