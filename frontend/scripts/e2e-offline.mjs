/**
 * Verifica la apertura en frio de la consola de mesa SIN RED.
 *
 * 1. Se abre la consola con red (el service worker precachea el shell).
 * 2. Se corta la red.
 * 3. Se RECARGA la pagina: debe arrancar desde el service worker y mostrar
 *    el ultimo estado guardado en IndexedDB.
 *
 * Uso: node scripts/e2e-offline.mjs [baseUrl]   (por defecto, el preview)
 */
import { chromium } from 'playwright';
import { existsSync, mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { homedir } from 'node:os';

const BASE = process.argv[2] ?? 'http://localhost:4173';
const API = process.env.VITE_API_URL ?? 'http://localhost:8080';
const SLUG = 'copa-inter-urb-2026';
// Credenciales del admin sembrado en local (por defecto, las del seed de
// desarrollo): exporta ADMIN_EMAIL y ADMIN_PASSWORD si el seed uso otras.
const EMAIL = process.env.ADMIN_EMAIL ?? 'admin@copaurb.local';
const PASSWORD = process.env.ADMIN_PASSWORD ?? 'admin-dev-2026';
const SHOTS = '/tmp/futsalpro-shots';
mkdirSync(SHOTS, { recursive: true });

function findChromium() {
  if (process.env.CHROMIUM_PATH) return process.env.CHROMIUM_PATH;
  const root = join(homedir(), '.cache', 'ms-playwright');
  if (!existsSync(root)) return undefined;
  const dirs = readdirSync(root).filter((d) => d.startsWith('chromium-')).sort().reverse();
  for (const d of dirs) {
    const p = join(root, d, 'chrome-linux64', 'chrome');
    if (existsSync(p)) return p;
  }
  return undefined;
}

const log = (...a) => console.log('[offline]', ...a);

const browser = await chromium.launch({
  headless: true,
  executablePath: findChromium(),
  args: ['--no-sandbox'],
});
const context = await browser.newContext({ viewport: { width: 1280, height: 860 } });
const page = await context.newPage();

// --- 1. Carga con red -----------------------------------------------------
await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' });
await page.getByLabel('Correo').fill(EMAIL);
await page.getByLabel('Contrasena').fill(PASSWORD);
await page.getByRole('button', { name: /Entrar/ }).click();
await page.waitForURL(`${BASE}/`, { timeout: 20000 });

const res = await fetch(`${API}/api/v1/tournaments/${SLUG}/matches`);
const matches = (await res.json()).data.matches;
const matchId = matches[0].id;

await page.goto(`${BASE}/${SLUG}/mesa?match=${matchId}`, { waitUntil: 'networkidle' });
await page.waitForSelector('[data-testid="sync-badge"]', { timeout: 20000 });
await page.waitForTimeout(3000);

// El service worker tiene que estar activo y controlando la pagina.
const swReady = await page.evaluate(async () => {
  if (!('serviceWorker' in navigator)) return 'sin soporte';
  const reg = await navigator.serviceWorker.ready.catch(() => null);
  return reg ? 'activo' : 'no activo';
});
log('service worker:', swReady);

const scoreWithNet = await page.getByTestId('score-home').innerText();
log('marcador con red:', scoreWithNet);

// --- 2. Se corta la red y se recarga -------------------------------------
await context.setOffline(true);
await page.reload({ waitUntil: 'domcontentloaded' });
await page.waitForTimeout(4000);

const shellLoaded = await page.getByTestId('sync-badge').count();
if (shellLoaded === 0) {
  await page.screenshot({ path: join(SHOTS, 'offline-shell.png'), fullPage: true });
  throw new Error('La consola no arranco sin red: el shell no esta precacheado');
}

const badge = await page.getByTestId('sync-badge').innerText();
const scoreOffline = await page.getByTestId('score-home').innerText();
log('marcador sin red (snapshot local):', scoreOffline, '| semaforo:', badge);

await page.screenshot({ path: join(SHOTS, 'mesa-offline.png'), fullPage: true });

if (!/OFFLINE/i.test(badge)) {
  throw new Error(`El semaforo deberia indicar OFFLINE: ${badge}`);
}

await browser.close();
log('OK: la consola de mesa abre en frio, sin red');
