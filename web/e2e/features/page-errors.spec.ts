import { expect, test } from '@playwright/test';
import { account, password, settingsSection } from '../support';

// Flows that once threw in the background while the page looked fine:
// switching between feature sections of the settings (#920) and walking
// through the guided tour (#921).
test('settings sections and the guided tour run without page errors', async ({ page }) => {
  const errors: string[] = [];
  page.on('pageerror', (e) => errors.push(e.message));

  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  await account(page, 'Settings');
  await settingsSection(page, 'Dashboard & widgets', 'Birthdays');
  await settingsSection(page, 'Dashboard & widgets', 'Holidays');
  await settingsSection(page, 'Dashboard & widgets', 'Parcels');
  expect(errors).toEqual([]);

  await settingsSection(page, 'My account', 'Account');
  await page.getByRole('button', { name: 'Restart the tour' }).click();
  const tour = page.getByRole('dialog', { name: 'Welcome to Waylight' });
  await expect(tour).toBeVisible();
  for (let i = 0; i < 10 && (await page.getByRole('button', { name: 'Next', exact: true }).count()); i++) {
    await page.getByRole('button', { name: 'Next', exact: true }).click();
  }
  await page.getByRole('button', { name: "Let's go" }).click();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  expect(errors).toEqual([]);
});
