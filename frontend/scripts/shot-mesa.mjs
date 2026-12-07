/**
 * Captura de pantalla de la consola de mesa (sesion de administrador).
 *
 * Uso: node scripts/shot-mesa.mjs [baseUrl]
 */
import { chromium } from 'playwright';
import { existsSync, mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { homedir } from 'node:os';

const BASE = process.argv[2] ?? 'http://localhost:5173';
const API = process.env.VITE_API_URL ?? 'http://localhost:8080';
const SLUG = 'copa-inter-urb-2026';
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

const browser = await chromium.launch({
  headless: true,
  executablePath: findChromium(),
  args: ['--no-sandbox'],
});
const context = await browser.newContext({ viewport: { width: 1280, height: 860 } });
const page = await context.newPage();

await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' });
await page.getByLabel('Correo').fill('admin@copaurb.local');
await page.getByLabel('Contrasena').fill('admin-dev-2026');
await page.getByRole('button', { name: /Entrar/ }).click();
await page.waitForURL(`${BASE}/`, { timeout: 15000 });

const res = await fetch(`${API}/api/v1/tournaments/${SLUG}/matches`);
const matches = (await res.json()).data.matches;
const matchId = matches[0].id;

await page.goto(`${BASE}/${SLUG}/mesa?match=${matchId}`, { waitUntil: 'networkidle' });
await page.waitForSelector('[data-testid="sync-badge"]');
await page.waitForTimeout(2500);
await page.screenshot({ path: join(SHOTS, 'mesa-admin.png'), fullPage: true });

// Vista de tablet (la que se usa en la cancha).
const tablet = await context.newPage();
await tablet.setViewportSize({ width: 1024, height: 768 });
await tablet.goto(`${BASE}/${SLUG}/mesa?match=${matchId}`, { waitUntil: 'networkidle' });
await tablet.waitForTimeout(2500);
await tablet.screenshot({ path: join(SHOTS, 'mesa-tablet.png'), fullPage: true });

await browser.close();
console.log('capturas en', SHOTS);
