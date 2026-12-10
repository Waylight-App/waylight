import { expect, test, type Page } from '@playwright/test';
import { account, boxOf, password, widgetMenu } from '../support';

/** Drags one resize handle of the first widget by the given pixels. */
async function drag(page: Page, axis: 'x' | 'y', by: number) {
  const handle = page.locator(`[data-widget-id] [data-resize="${axis}"]`).first();
  await handle.scrollIntoViewIfNeeded();
  const box = await boxOf(handle);
  const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x + (axis === 'x' ? by : 0), y + (axis === 'y' ? by : 0), { steps: 5 });
  await page.mouse.up();
}

test('widgets resize at their edges and can take their height from the content (#1047)', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  await account(page, 'Edit');
  await page.getByRole('button', { name: '+ Tab' }).click();
  await page.getByRole('textbox', { name: 'Name' }).fill('Resize');
  await page.getByRole('button', { name: 'Create' }).click();
  await page.getByRole('button', { name: '+ Add widget' }).click();
  await page.getByRole('searchbox', { name: 'Search widgets…' }).fill('countdown');
  await page.getByRole('button', { name: /^Countdown/ }).click();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  const card = page.locator('[data-widget-id]').first();
  await expect(card).toBeVisible();

  // A new widget has a dynamic height.
  const menu = await widgetMenu(page, 'Countdowns');
  const dynamic = menu.getByRole('checkbox', { name: 'Dynamic size' });
  await expect(dynamic).toBeChecked();
  // Escape closes the menu and keeps edit mode, even before the menu has the focus.
  await expect(menu).toBeFocused();
  await menu.evaluate((el) => el.blur());
  await page.keyboard.press('Escape');
  await expect(menu).toBeHidden();
  await expect(page.getByRole('button', { name: '✓ Done' })).toBeVisible();

  const before = await boxOf(card);
  // The text keeps its size however wide a dynamic widget gets.
  const text = card.locator('.body');
  await expect(text).toHaveCSS('font-size', '15px');
  await drag(page, 'x', 250);
  await expect.poll(async () => (await boxOf(card)).width).toBeGreaterThan(before.width + 100);
  await expect(text).toHaveCSS('font-size', '15px');

  // A height set by hand ends the dynamic height and is stored.
  const { height } = await boxOf(card);
  await drag(page, 'y', 220);
  await expect.poll(async () => (await boxOf(card)).height).toBeGreaterThan(height + 100);
  const resized = await boxOf(card);
  await page.reload();
  await page.getByRole('button', { name: 'Resize', exact: true }).click();
  await expect.poll(async () => (await boxOf(card)).height).toBe(resized.height);

  // Switched on again, the card is only as high as its content needs.
  await account(page, 'Edit');
  await (await widgetMenu(page, 'Countdowns')).getByRole('checkbox', { name: 'Dynamic size' }).check();
  await expect.poll(async () => (await boxOf(card)).height).toBeLessThan(resized.height);
});
