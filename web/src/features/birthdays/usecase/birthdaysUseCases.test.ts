import { describe, expect, it, vi } from 'vitest';
import { type BirthdaysGateway, BirthdaysUseCases, InvalidBirthday } from './birthdaysUseCases';

function gateway(): BirthdaysGateway {
  return {
    upcoming: vi.fn(async () => []),
    add: vi.fn(async () => {}),
    remove: vi.fn(async () => {}),
    importFile: vi.fn(async () => ({ added: 1, duplicates: 0 })),
    settings: vi.fn(),
    saveSettings: vi.fn(async (s) => ({ ...s, hasPassword: true })),
  };
}

describe('BirthdaysUseCases', () => {
  it('validates before sending', async () => {
    const g = gateway();
    const uc = new BirthdaysUseCases(g);
    await expect(uc.add({ name: ' ', date: '2000-01-01', yearKnown: true })).rejects.toBeInstanceOf(
      InvalidBirthday,
    );
    expect(g.add).not.toHaveBeenCalled();
    await uc.add({ name: 'Anna', date: '1990-11-20', yearKnown: false });
    expect(g.add).toHaveBeenCalledWith('Anna', 11, 20, 0);
  });

  it('stores the calendar link without touching the other settings', async () => {
    const g = gateway();
    vi.mocked(g.settings).mockResolvedValue({
      remindEnabled: true,
      remindAt: '07:30',
      cardDavUrl: 'https://x/',
      icsUrl: '',
      username: 'u',
      hasPassword: true,
    });
    await new BirthdaysUseCases(g).connectCalendar(' https://c/b.ics ');
    expect(g.saveSettings).toHaveBeenCalledWith(
      expect.objectContaining({
        remindAt: '07:30',
        cardDavUrl: 'https://x/',
        icsUrl: 'https://c/b.ics',
        password: '',
      }),
    );
    // The API rejects unknown fields, so the read-only flag must not be sent back.
    expect(vi.mocked(g.saveSettings).mock.calls[0]?.[0]).not.toHaveProperty('hasPassword');
  });

  it('reads the file and trims the address book and calendar fields', async () => {
    const g = gateway();
    const uc = new BirthdaysUseCases(g);
    await uc.importFile({ text: async () => 'BEGIN:VCARD' });
    expect(g.importFile).toHaveBeenCalledWith('BEGIN:VCARD');
    await uc.saveSettings({
      remindEnabled: false,
      remindAt: '08:00',
      cardDavUrl: ' https://x/ ',
      icsUrl: ' https://c/b.ics ',
      username: ' u ',
      password: '',
    });
    expect(g.saveSettings).toHaveBeenCalledWith(
      expect.objectContaining({ cardDavUrl: 'https://x/', icsUrl: 'https://c/b.ics', username: 'u' }),
    );
  });
});
