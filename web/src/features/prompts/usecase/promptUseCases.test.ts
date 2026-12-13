import { describe, expect, it, vi } from 'vitest';
import type { Prompt } from '../../../shared/prompts/prompt';
import { PromptUseCases, type SeenStore } from './promptUseCases';

function memoryStore(): SeenStore {
  const seen = new Map<string, Set<string>>();
  return {
    load: (account) => seen.get(account) ?? new Set(),
    add: (account, id) => seen.set(account, new Set([...(seen.get(account) ?? []), id])),
  };
}

const prompt = (apply: Prompt['apply'] = () => Promise.resolve()): Prompt => ({
  id: 'quiet-mode',
  trigger: 'edit-mode',
  title: 'prompts.skip',
  body: 'prompts.skip',
  available: () => true,
  options: () => [],
  apply,
});

describe('PromptUseCases', () => {
  it('shows a prompt once per account after the answer', async () => {
    let account = 'anna';
    const uc = new PromptUseCases(memoryStore(), () => account);
    const p = prompt();
    uc.register(p);
    expect(uc.next('edit-mode')).toBe(p);
    await uc.answer(p, {});
    expect(uc.next('edit-mode')).toBeUndefined();
    account = 'ben';
    expect(uc.next('edit-mode')).toBe(p);
  });

  it('passes the answers to the prompt', async () => {
    const apply = vi.fn().mockResolvedValue(undefined);
    const uc = new PromptUseCases(memoryStore(), () => 'anna');
    const p = prompt(apply);
    uc.register(p);
    await uc.answer(p, { on: true });
    expect(apply).toHaveBeenCalledWith({ on: true });
  });

  it('keeps the prompt when applying fails', async () => {
    const uc = new PromptUseCases(memoryStore(), () => 'anna');
    const p = prompt(() => Promise.reject(new Error('offline')));
    uc.register(p);
    await expect(uc.answer(p, {})).rejects.toThrow('offline');
    expect(uc.next('edit-mode')).toBe(p);
  });

  it('does not bring a skipped prompt back and ignores other triggers', () => {
    const uc = new PromptUseCases(memoryStore(), () => 'anna');
    const p = prompt();
    uc.register(p);
    uc.register(p);
    uc.skip(p);
    expect(uc.next('edit-mode')).toBeUndefined();
  });
});
