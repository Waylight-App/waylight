import { describe, expect, it } from 'vitest';
import {
  backgroundCss,
  backgroundTile,
  BUILTIN_BACKGROUNDS,
  dayPhase,
  isValidBackground,
  pageBackgroundCss,
  SPECIAL_SCENE_NAMES,
  specialScene,
} from './background';

describe('backgrounds', () => {
  it('accepts the four forms the server accepts', () => {
    for (const v of ['', 'https://img.example/a.jpg', 'builtin:dusk', '/api/appearance/backgrounds/abc'])
      expect(isValidBackground(v)).toBe(true);
    for (const v of [
      'ftp://x',
      'https://x/a.jpg) red',
      '/etc/passwd',
      'builtin:Dusk!',
      'javascript:alert(1)',
    ])
      expect(isValidBackground(v)).toBe(false);
  });

  it('turns values into CSS', () => {
    expect(backgroundCss('')).toBeNull();
    expect(backgroundCss('builtin:dusk')).toBe(BUILTIN_BACKGROUNDS[0]?.css);
    expect(backgroundCss('builtin:unknown')).toBeNull();
    expect(backgroundCss('/api/appearance/backgrounds/a1')).toBe('url("/api/appearance/backgrounds/a1")');
    expect(backgroundCss('https://x/a.jpg')).toBe('url("https://x/a.jpg")');
  });

  it('derives the phase of the day, wrapping at midnight', () => {
    const at = (h: number) => dayPhase(new Date(2026, 0, 1, h));
    expect([at(5), at(6), at(16), at(17), at(21), at(22), at(0)]).toEqual([
      'night',
      'morning',
      'morning',
      'evening',
      'evening',
      'night',
      'night',
    ]);
  });

  it('makes the dot grid stronger as the day goes on', () => {
    const share = (h: number) => backgroundCss('builtin:dots', new Date(2026, 0, 1, h));
    expect(share(9)).not.toBe(share(19));
    expect(share(19)).not.toBe(share(23));
    expect(backgroundTile('builtin:dots')).toBe('24px 24px');
    expect(backgroundTile('builtin:dusk')).toBeNull();
    expect(isValidBackground('builtin:dots')).toBe(true);
  });

  it('dissolves every scene into the page colour', () => {
    const scenes = BUILTIN_BACKGROUNDS.filter((b) => b.name.startsWith('scene-'));
    expect(scenes.map((b) => b.name)).toEqual(['scene-horizon', 'scene-lamp', 'scene-stars']);
    for (const b of scenes) {
      expect(b.css.startsWith('linear-gradient(to bottom, transparent 0%, var(--color-bg)')).toBe(true);
      expect(b.css).not.toMatch(/#[0-9a-f]{3,8}\b/i);
      expect(isValidBackground(`builtin:${b.name}`)).toBe(true);
    }
  });

  it('knows the animated scenes and keeps them off the page CSS', () => {
    for (const name of SPECIAL_SCENE_NAMES) {
      const value = `builtin:special-${name}`;
      expect(specialScene(value)).toBe(name);
      expect(isValidBackground(value)).toBe(true);
      expect(backgroundCss(value)).toContain('var(--color-bg)');
      expect(pageBackgroundCss(value)).toBeNull();
    }
    expect(specialScene('builtin:special-unknown')).toBeUndefined();
    expect(specialScene('builtin:scene-lamp')).toBeUndefined();
    expect(pageBackgroundCss('builtin:scene-lamp')).toBe(backgroundCss('builtin:scene-lamp'));
  });
});
