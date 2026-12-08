import { expect, test } from '@playwright/test';
import { password } from '../support';

// #856: the search panel says that results are loading and does not scroll
// while everything fits. The service worker would answer instead of page.route.
test.use({ serviceWorkers: 'block' });

test('the search panel shows pending results and fits its content', async ({ page }) => {
  let release = () => {};
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route('**/api/bookmarks', async (route) => {
    await held;
    await route.continue();
  });
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  await page.keyboard.press('Control+k');
  await page.getByRole('combobox', { name: 'Quick search (Ctrl+K or /)' }).fill('zzqx');
  await expect(page.getByText('Loading results…')).toBeVisible();
  release();
  await expect(page.getByText('Loading results…')).toHaveCount(0);

  const panel = page.locator('.search .panel');
  await expect(panel).toBeVisible();
  await expect.poll(() => panel.evaluate((el) => el.scrollHeight - el.clientHeight)).toBe(0);
});
