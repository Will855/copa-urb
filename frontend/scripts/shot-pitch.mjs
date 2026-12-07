/**
 * Capturas de la vista de cancha (`/:slug/jugadores`) en escritorio y movil.
 *
 * Uso: node scripts/shot-pitch.mjs [baseUrl]
 */
import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { launch } from './_browser.mjs';

const BASE = process.argv[2] ?? 'http://localhost:5173';
const SLUG = 'copa-inter-urb-2026';
const SHOTS = '/tmp/futsalpro-shots';
mkdirSync(SHOTS, { recursive: true });

const browser = await launch();

const shots = [
  { name: 'pitch-desktop', viewport: { width: 1280, height: 900 } },
  { name: 'pitch-mobile', viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 },
];

for (const s of shots) {
  const context = await browser.newContext({
    viewport: s.viewport,
    deviceScaleFactor: s.deviceScaleFactor ?? 1,
  });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));
  page.on('console', (m) => {
    if (m.type() === 'error') errors.push(m.text());
  });

  await page.goto(`${BASE}/${SLUG}/jugadores`, { waitUntil: 'networkidle' });
  await page.waitForSelector('text=Suplentes', { timeout: 15000 });
  await page.waitForTimeout(600);
  await page.screenshot({ path: join(SHOTS, `${s.name}.png`), fullPage: true });

  // Ficha del jugador: se toca el dorsal 10 (capitan).
  await page.getByRole('button', { name: /Dorsal 10/ }).first().click();
  await page.waitForSelector('[role="dialog"]', { timeout: 5000 });
  await page.waitForTimeout(900);
  await page.screenshot({ path: join(SHOTS, `${s.name}-ficha.png`) });
  await page.keyboard.press('Escape');

  // Equipo con datos de partido: Los Olivos FC.
  await page.getByRole('button', { name: /Los Olivos FC/ }).click();
  await page.waitForTimeout(500);
  await page.screenshot({ path: join(SHOTS, `${s.name}-olivos.png`), fullPage: true });

  await page.keyboard.press('Escape');

  // Equipo con un suspendido (portero con roja): el hueco queda vacio.
  await page.getByRole('button', { name: /Altos del Pinar/ }).click();
  await page.waitForTimeout(500);
  await page.screenshot({ path: join(SHOTS, `${s.name}-pinar.png`), fullPage: true });

  await page.getByRole('button', { name: /Los Olivos FC/ }).click();
  await page.waitForTimeout(300);
  await page.getByRole('button', { name: /Dorsal 7,/ }).first().click();
  await page.waitForSelector('[role="dialog"]', { timeout: 5000 });
  await page.waitForTimeout(1200);
  await page.screenshot({ path: join(SHOTS, `${s.name}-ficha-olivos.png`) });

  console.log(`${s.name}: ${errors.length ? errors.join(' | ') : 'ok'}`);
  await context.close();
}

await browser.close();
console.log('capturas en', SHOTS);
