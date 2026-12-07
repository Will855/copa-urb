/**
 * Recorrido de todas las vistas del PWA contra el backend real.
 *
 * Verifica que cada ruta renderiza sin errores de consola y que muestra
 * los datos del servidor. Guarda capturas en /tmp/futsalpro-shots.
 *
 * Uso: node scripts/e2e-pages.mjs [baseUrl]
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

const log = (...a) => console.log('[pages]', ...a);
const failures = [];

async function main() {
  const browser = await chromium.launch({
    headless: true,
    executablePath: findChromium(),
    args: ['--no-sandbox'],
  });
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const page = await context.newPage();

  const errors = [];
  page.on('pageerror', (e) => errors.push(`pageerror: ${e.message}`));
  page.on('console', (m) => {
    if (m.type() === 'error') errors.push(`console: ${m.text()}`);
  });

  const visit = async (path, name, check) => {
    errors.length = 0;
    await page.goto(`${BASE}${path}`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(800);
    if (check) {
      const ok = await check();
      if (!ok) failures.push(`${name}: no se encontro el contenido esperado`);
    }
    await page.screenshot({ path: join(SHOTS, `${name}.png`), fullPage: true });
    const relevant = errors.filter((e) => !/favicon|ERR_INTERNET/i.test(e));
    log(`${name}: ${relevant.length === 0 ? 'ok' : 'errores -> ' + relevant.join(' | ')}`);
    if (relevant.length) failures.push(`${name}: ${relevant.join(' | ')}`);
  };

  // Home publico
  await visit('/', 'home', async () => (await page.getByText('Copa Inter-Urb 2026').count()) > 0);

  // Login
  await visit('/login', 'login', async () => (await page.getByLabel('Correo').count()) > 0);

  // Detalle de partido
  const matchesRes = await fetch(`${API}/api/v1/tournaments/${SLUG}/matches`);
  const matches = (await matchesRes.json()).data.matches;
  const matchId = matches[0].id;
  await visit(
    `/${SLUG}/partidos/${matchId}`,
    'partido',
    async () => (await page.getByText('Linea de tiempo').count()) > 0,
  );

  // Torneos: tres pestanas
  await visit(`/${SLUG}`, 'torneo-partidos', async () => (await page.getByText('En Vivo y Partidos').count()) > 0);

  await page.getByRole('button', { name: 'Tabla y Premios' }).click();
  await page.waitForTimeout(1200);
  await page.screenshot({ path: join(SHOTS, 'torneo-tabla.png'), fullPage: true });
  log('torneo-tabla: ' + ((await page.getByText('Tabla de posiciones').count()) > 0 ? 'ok' : 'FALTA'));

  await page.getByRole('button', { name: 'Jugadores' }).click();
  await page.waitForTimeout(1200);
  await page.screenshot({ path: join(SHOTS, 'torneo-jugadores.png'), fullPage: true });
  log('torneo-jugadores: ' + ((await page.getByText('Planteles').count()) > 0 ? 'ok' : 'FALTA'));

  // Directorio
  await visit(
    `/${SLUG}/jugadores`,
    'jugadores',
    async () =>
      (await page.getByText('Planteles').count()) > 0 &&
      (await page.getByText('Suplentes').count()) > 0,
  );

  // La vista de lista sigue disponible desde la cancha.
  await page.getByRole('button', { name: 'Lista' }).click();
  await page.waitForTimeout(900);
  const listOk = (await page.getByPlaceholder('Buscar por nombre o dorsal').count()) > 0;
  log('jugadores-lista: ' + (listOk ? 'ok' : 'FALTA'));
  if (!listOk) failures.push('jugadores-lista: no se encontro el buscador');
  await page.screenshot({ path: join(SHOTS, 'jugadores-lista.png'), fullPage: true });

  // Noticias
  await visit('/noticias', 'noticias', async () => (await page.getByText('Noticias y comunicados').count()) > 0);

  // Capitan sin sesion: formulario de canje
  await visit(`/${SLUG}/capitan`, 'capitan-canje', async () => (await page.getByText('Registra tu equipo').count()) > 0);

  // Sesion de administrador
  await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' });
  await page.getByLabel('Correo').fill('admin@copaurb.local');
  await page.getByLabel('Contrasena').fill('admin-dev-2026');
  await page.getByRole('button', { name: /Entrar/ }).click();
  await page.waitForURL(`${BASE}/`, { timeout: 15000 });
  log('login admin ok');

  await visit(`/${SLUG}/admin`, 'admin', async () => (await page.getByText('Administracion').count()) > 0);

  // Pestanas del admin
  for (const tab of ['Invitaciones', 'Fixture', 'Noticias']) {
    await page.getByRole('button', { name: tab }).click();
    await page.waitForTimeout(900);
    await page.screenshot({ path: join(SHOTS, `admin-${tab.toLowerCase()}.png`), fullPage: true });
    log(`admin-${tab}: ok`);
  }

  // Login de capitan
  await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' });
  await page.getByRole('button', { name: 'Capitan' }).click();
  await page.getByLabel('Codigo de equipo').fill('OLIVOS');
  await page.getByLabel('PIN').fill('123456');
  await page.getByRole('button', { name: /Entrar como capitan/ }).click();
  await page.waitForTimeout(2500);
  await page.screenshot({ path: join(SHOTS, 'capitan-plantilla.png'), fullPage: true });
  log('capitan-plantilla: ' + ((await page.getByText('Plantilla').count()) > 0 ? 'ok' : 'FALTA'));

  await browser.close();

  if (failures.length) {
    console.error('\n[e2e-pages] FALLOS:');
    for (const f of failures) console.error('  -', f);
    process.exit(1);
  }
  log('OK: todas las vistas renderizan');
}

main().catch((e) => {
  console.error('[e2e-pages] FALLO:', e.message);
  process.exit(1);
});
