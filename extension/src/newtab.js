import { dashboardUrl, healthUrl } from './url.js';
import { loadBase, loadMode } from './storage.js';
import { LOCAL_APP, startTarget } from './start.js';

// The new tab: the dashboard on the user's server, the bundled app in local
// mode (ADR 0019), or the setup page that explains both. The health check is a
// no-cors request, so the extension needs no host permission; an opaque
// answer is enough to know the server is there.
const message = document.getElementById('message');
const retry = document.getElementById('retry');

function show(text) {
  message.textContent = text;
  document.body.classList.add('problem');
}

async function go() {
  const [base, mode] = await Promise.all([loadBase(), loadMode()]);
  const target = startTarget({ base, mode });
  if (target === 'local') {
    location.replace(LOCAL_APP);
    return;
  }
  if (target === 'choose') {
    location.replace('options.html');
    return;
  }
  try {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 5000);
    await fetch(healthUrl(base), { mode: 'no-cors', cache: 'no-store', signal: controller.signal });
    clearTimeout(timer);
    location.replace(dashboardUrl(base));
  } catch {
    show(`${base} is not reachable right now.`);
    retry.hidden = false;
  }
}

retry.addEventListener('click', () => location.reload());
go();
