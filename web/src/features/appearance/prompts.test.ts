import { describe, expect, it, vi } from 'vitest';
import { defaultQuietHours } from '../../shared/theme/quiet';
import { quietModePrompt } from './prompts';

describe('quietModePrompt (#1107)', () => {
  const make = (current = defaultQuietHours, available = true) => {
    const save = vi.fn().mockResolvedValue(undefined);
    return { save, prompt: quietModePrompt({ current: () => current, save, available: () => available }) };
  };

  it('is asked on entering edit mode and starts at the current value', () => {
    const { prompt } = make({ enabled: true, start: '23:00', end: '06:00' });
    expect(prompt.trigger).toBe('edit-mode');
    expect(prompt.options()).toEqual([
      { kind: 'toggle', id: 'enabled', label: 'appearance.quiet_mode_on', value: true },
    ]);
  });

  it('saves the answer and keeps the times', async () => {
    const { prompt, save } = make({ enabled: false, start: '23:00', end: '06:00' });
    await prompt.apply({ enabled: true });
    expect(save).toHaveBeenCalledWith({ enabled: true, start: '23:00', end: '06:00' });
    await prompt.apply({ enabled: false });
    expect(save).toHaveBeenLastCalledWith({ enabled: false, start: '23:00', end: '06:00' });
  });

  it('follows the availability of the setting', () => {
    expect(make(defaultQuietHours, false).prompt.available()).toBe(false);
  });
});
