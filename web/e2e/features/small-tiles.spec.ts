import { expect, test } from '@playwright/test';
import { account, password, widgetMenu } from '../support';

// The service worker would answer instead of page.route.
test.use({ serviceWorkers: 'block' });

test('a small tile in its empty state neither scrolls nor cuts off its title or actions (#1067)', async ({
  page,
}) => {
  // Other specs create lists on the shared account; this one needs none.
  await page.route('**/api/shopping/lists', (route) =>
    route.request().method() === 'GET'
      ? route.fulfill({ json: { lists: [], caldav: false, current: '' } })
      : route.continue(),
  );
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  await account(page, 'Edit');
  await page.getByRole('button', { name: '+ Tab' }).click();
  await page.getByRole('textbox', { name: 'Name' }).fill('Small tiles');
  await page.getByRole('button', { name: 'Create' }).click();
  await page.getByRole('button', { name: '+ Add widget' }).click();
  await page.getByRole('searchbox', { name: 'Search widgets…' }).fill('einkauf');
  await page.getByRole('button', { name: /^Shopping list/ }).click();
  await (
    await widgetMenu(page, 'Shopping list')
  )
    .getByRole('combobox', { name: 'Size of Shopping list' })
    .selectOption('small');
  await account(page, 'Done');

  const create = page.getByRole('button', { name: 'Create list' });
  const connect = page.getByRole('button', { name: 'Connect a list' });
  await expect(create).toBeVisible();
  await expect(connect).toBeVisible();

  const tile = page.locator('article.widget', { has: page.getByRole('heading', { name: 'Shopping list' }) });
  const content = tile.locator('.content');
  const noScroll = () => content.evaluate((el) => el.scrollHeight <= el.clientHeight);
  // Every action lies inside the tile's content box.
  const inside = () =>
    content.evaluate((box) => {
      const area = box.getBoundingClientRect();
      return [...box.querySelectorAll('button')].every((b) => {
        const r = b.getBoundingClientRect();
        return r.top >= area.top && r.bottom <= area.bottom + 1 && r.right <= area.right + 1;
      });
    });
  expect(await noScroll(), 'the tile content must not scroll').toBe(true);
  expect(await inside()).toBe(true);

  // The longer German labels fit as well.
  await create.evaluate((el) => (el.textContent = 'Liste anlegen'));
  await connect.evaluate((el) => (el.textContent = 'Liste verbinden'));
  expect(await noScroll()).toBe(true);
  expect(await inside()).toBe(true);

  // The title is not cut off by the freshness text.
  const title = tile.locator('.widget-header .title');
  expect(await title.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
});
