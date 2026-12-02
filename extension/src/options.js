import { importUrl, normaliseBase } from './url.js';
import { loadBase, loadMode, saveBase, saveMode } from './storage.js';
import { LOCAL_APP } from './start.js';

const form = document.getElementById('form');
const input = document.getElementById('base');
const status = document.getElementById('status');
const move = document.getElementById('move');
const importLink = document.getElementById('import');
const importHint = document.getElementById('import-hint');

// With a server address, the second step links straight to its Transfer settings.
function showImport(base) {
  importLink.hidden = !base;
  importHint.hidden = Boolean(base);
  if (base) importLink.href = importUrl(base);
}

async function init() {
  const [base, mode] = await Promise.all([loadBase(), loadMode()]);
  input.value = base;
  // Someone who used the local mode may want to take their data along.
  move.hidden = mode !== 'local';
  showImport(base);
}

document.getElementById('local').addEventListener('click', async () => {
  await saveMode('local');
  location.assign(LOCAL_APP);
});

form.addEventListener('submit', async (e) => {
  e.preventDefault();
  const base = normaliseBase(input.value);
  if (!base) {
    status.textContent = 'Enter an http(s) address such as http://homeserver:8090 (no user name, query or #).';
    return;
  }
  const wasLocal = (await loadMode()) === 'local';
  await Promise.all([saveBase(base), saveMode('server')]);
  input.value = base;
  showImport(base);
  if (wasLocal) {
    status.textContent = 'Saved. New tabs now open your dashboard. Take your data along with the two steps below.';
    return;
  }
  // The new tab checks that the server answers before it opens the dashboard.
  location.assign('newtab.html');
});

init();
