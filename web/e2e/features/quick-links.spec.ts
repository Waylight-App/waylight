import { expect, test } from '@playwright/test';
import { account, password } from '../support';

// Quick links (#859): the widget shows bookmarks as tiles, the digits open
// them and Alt and a digit switch tabs. Works on a tab of its own, which is
// removed at the end, so the other specs see the same state.
test('quick links open with the digits 1 to 9 (#859)', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  const status = await (await page.request.get('/api/auth/status')).json();
  const headers = { 'X-CSRF-Token': status.csrfToken as string };
  const created = await page.request.post('/api/bookmarks', {
    headers,
    data: {
      title: 'Quick link e2e',
      url: 'https://quick-link.example/',
      folderId: '',
      description: '',
      tags: [],
    },
  });
  expect(created.ok()).toBeTruthy();
  const bookmark = await created.json();

  await account(page, 'Edit');
  await page.getByRole('button', { name: '+ Tab' }).click();
  await page.getByRole('textbox', { name: 'Name' }).fill('Quick');
  await page.getByRole('button', { name: 'Create' }).click();
  // A new tab offers rules (#673); decline them.
  const offer = page.getByTestId('tab-rule-offer');
  await offer.getByRole('button', { name: 'No, thanks' }).click();
  await page.getByRole('button', { name: '+ Add widget' }).click();
  await page.getByRole('button', { name: /^Quick links/ }).click();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await account(page, 'Done');

  const tile = page.getByRole('link', { name: /Quick link e2e/ });
  await expect(tile).toHaveAttribute('aria-keyshortcuts', /^[1-9]$/);

  // The default size is three rows high and keeps the names (#1049): the
  // icons-only layout would shrink the name to a single pixel.
  const name = tile.getByText('Quick link e2e');
  expect((await name.boundingBox())?.width).toBeGreaterThan(1);

  // The digit opens the link, but not while a field has the focus.
  await page.locator('h1').first().click();
  // The sandbox has no outbound network: answer the request ourselves.
  await page.context().route('https://quick-link.example/**', (route) => route.fulfill({ body: 'ok' }));
  const popup = page.waitForEvent('popup');
  await page.keyboard.press((await tile.getAttribute('aria-keyshortcuts')) as string);
  const opened = await popup;
  await opened.waitForLoadState();
  expect(opened.url()).toContain('quick-link.example');
  await opened.close();

  // Alt and a digit switch the tab; the plain digit no longer does.
  await page.keyboard.press('Alt+1');
  await expect(page.getByRole('button', { name: 'Home', exact: true })).toHaveAttribute(
    'aria-current',
    'page',
  );

  const tabs = page.getByRole('navigation', { name: 'Dashboard tabs' });
  await tabs.getByRole('button', { name: 'Quick', exact: true }).click();
  await account(page, 'Edit');
  await tabs.locator('.tab', { hasText: 'Quick' }).getByRole('button', { name: 'Tab actions' }).click();
  await page.getByRole('menuitem', { name: 'Delete tab' }).click();
  await page.getByRole('dialog', { name: 'Delete tab' }).getByRole('button', { name: 'Delete tab' }).click();
  await account(page, 'Done');
  await page.request.delete(`/api/bookmarks/${bookmark.id}`, { headers });
});
