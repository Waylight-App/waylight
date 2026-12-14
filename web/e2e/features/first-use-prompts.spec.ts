import { expect, test } from '@playwright/test';
import { password } from '../support';

// The other specs start with the question answered; this one starts fresh.
test.use({ storageState: { cookies: [], origins: [] } });

// A failed run must not leave the quiet mode on for the specs that follow.
test.afterEach(async ({ page }) => {
  const status = await (await page.request.get('/api/auth/status')).json();
  const current = await (await page.request.get('/api/appearance')).json();
  await page.request.put('/api/appearance', {
    headers: { 'X-CSRF-Token': status.csrfToken as string },
    data: { ...current, quietHours: { enabled: false, start: '22:00', end: '07:00' } },
  });
});

test('the first edit mode asks about quiet mode once (#1107)', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  const question = page.getByRole('dialog', { name: 'Calm the dashboard at night?' });
  await page.keyboard.press('e');
  await expect(question).toBeVisible();
  await question.getByLabel('Calm the dashboard at night').check();
  await question.getByRole('button', { name: 'Apply' }).click();
  await expect(question).toHaveCount(0);
  const saved = await (await page.request.get('/api/appearance')).json();
  expect(saved.quietHours.enabled).toBe(true);

  // Edit mode itself is unchanged, and the question does not come back.
  await expect(page.getByRole('button', { name: '+ Add widget' })).toBeVisible();
  await page.keyboard.press('e');
  await page.keyboard.press('e');
  await expect(question).toHaveCount(0);
  await page.reload();
  await expect(page.getByTestId('dashboard')).toBeVisible();
  await page.keyboard.press('e');
  await expect(page.getByRole('button', { name: '+ Add widget' })).toBeVisible();
  await expect(question).toHaveCount(0);
});

test('skipping the question leaves quiet mode as it is (#1107)', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  await page.keyboard.press('e');
  const question = page.getByRole('dialog', { name: 'Calm the dashboard at night?' });
  await question.getByRole('button', { name: 'Skip' }).click();
  await expect(question).toHaveCount(0);
  const saved = await (await page.request.get('/api/appearance')).json();
  expect(saved.quietHours.enabled).toBe(false);
});
