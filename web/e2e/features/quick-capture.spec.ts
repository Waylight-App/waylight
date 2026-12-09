import { expect, test } from '@playwright/test';
import { password, openSettings } from '../support';

test('quick capture saves a shared page only after confirming (#66, #902)', async ({ page }) => {
  const shared = new URLSearchParams({ url: 'https://example.org/article', title: 'An article', text: '' });
  // Not signed in yet: the capture page waits behind the login.
  await page.goto(`/capture?${shared}`);
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByRole('heading', { name: 'Save to Waylight' })).toBeVisible();
  await expect(page.getByRole('radio', { name: 'Bookmark' })).toBeChecked();
  await expect(page.getByLabel('Title')).toHaveValue('An article');
  await expect(page.getByLabel('Link')).toHaveValue('https://example.org/article');
  // Opening the page saved nothing.
  const before = await (await page.request.get('/api/bookmarks')).text();
  expect(before).not.toContain('example.org/article');

  await page.getByRole('button', { name: 'Save bookmark' }).click();
  await expect(page.getByRole('heading', { name: 'Bookmark saved' })).toBeVisible();
  expect(await (await page.request.get('/api/bookmarks')).text()).toContain('example.org/article');
  await page.getByRole('button', { name: 'Undo' }).click();
  await expect(page.getByRole('heading', { name: 'Removed again' })).toBeVisible();
  expect(await (await page.request.get('/api/bookmarks')).text()).not.toContain('example.org/article');

  // A bookmark goes into the folder chosen under "Add to".
  const status = await (await page.request.get('/api/auth/status')).json();
  const headers = { 'X-CSRF-Token': status.csrfToken as string };
  const folder = await (
    await page.request.post('/api/bookmarks/folders', { headers, data: { name: 'Reading list' } })
  ).json();
  await page.goto(`/capture?${shared}`);
  await page.getByLabel('Add to').selectOption({ label: 'Bookmarks · Reading list' });
  await page.getByRole('button', { name: 'Save bookmark' }).click();
  await expect(page.getByText('in Bookmarks · Reading list')).toBeVisible();
  const inFolder = await (await page.request.get(`/api/bookmarks?folder=${folder.id}`)).text();
  expect(inFolder).toContain('example.org/article');

  // Shared text becomes a note; the bookmarklet is offered in the settings.
  await page.goto(`/capture?${new URLSearchParams({ text: 'Idee: Fahrradtour' })}`);
  await expect(page.getByRole('radio', { name: 'Note' })).toBeChecked();
  await expect(page.getByLabel('Text')).toHaveValue('Idee: Fahrradtour');
  await page.goto('/');
  await openSettings(page, 'Dashboard & widgets', 'Search');
  await expect(page.getByRole('link', { name: '＋ Waylight' })).toHaveAttribute(
    'href',
    /^javascript:.*\/capture\?url=/,
  );
});

test('the saved popup opens the dashboard in a new tab and closes itself (#1044)', async ({
  page,
  context,
}) => {
  await page.goto('/');
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page.getByTestId('dashboard')).toBeVisible();

  const shared = new URLSearchParams({ url: 'https://example.org/popup', title: 'A popup page' });
  const popupPromise = page.waitForEvent('popup');
  await page.evaluate(
    (q) => window.open(`/capture?${q}`, '_blank', 'popup,width=520,height=640'),
    shared.toString(),
  );
  const popup = await popupPromise;
  await popup.getByRole('button', { name: 'Save bookmark' }).click();
  const tabPromise = context.waitForEvent('page');
  // The popup closes while the click is still being reported.
  await popup
    .getByRole('link', { name: 'Open dashboard' })
    .click({ noWaitAfter: true })
    .catch((e: unknown) => {
      if (!popup.isClosed()) throw e;
    });
  const tab = await tabPromise;
  await expect(tab.getByTestId('dashboard')).toBeVisible();
  await expect.poll(() => popup.isClosed()).toBe(true);
});
