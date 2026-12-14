import { describe, expect, it } from 'vitest';
import type { Prompt } from '../../../shared/prompts/prompt';
import { initialAnswers, nextPrompt } from './prompts';

const prompt = (id: string, available = true): Prompt => ({
  id,
  trigger: 'edit-mode',
  title: 'prompts.skip',
  body: 'prompts.skip',
  available: () => available,
  options: () => [],
  apply: () => Promise.resolve(),
});

describe('nextPrompt', () => {
  it('returns the first unseen prompt that applies', () => {
    const list = [prompt('a'), prompt('b', false), prompt('c')];
    expect(nextPrompt(list, 'edit-mode', new Set())?.id).toBe('a');
    expect(nextPrompt(list, 'edit-mode', new Set(['a']))?.id).toBe('c');
  });
  it('returns nothing when all are seen or unavailable', () => {
    expect(nextPrompt([prompt('a')], 'edit-mode', new Set(['a']))).toBeUndefined();
    expect(nextPrompt([prompt('a', false)], 'edit-mode', new Set())).toBeUndefined();
    expect(nextPrompt([], 'edit-mode', new Set())).toBeUndefined();
  });
});

describe('initialAnswers', () => {
  it('starts with the current values', () => {
    expect(
      initialAnswers([
        { kind: 'toggle', id: 'on', label: 'prompts.skip', value: true },
        { kind: 'choice', id: 'when', label: 'prompts.skip', value: 'late', choices: [] },
      ]),
    ).toEqual({ on: true, when: 'late' });
  });
});
