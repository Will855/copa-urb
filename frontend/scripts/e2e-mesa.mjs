/**
 * Prueba end-to-end de la consola de mesa tecnica contra el backend real.
 *
 * Verifica el requisito mas critico del producto: registrar goles SIN
 * RED y que, al volver la conexion, el marcador del servidor sea exacto
 * (ni un gol de mas, ni uno de menos).
 *
 * Uso:
 *   node scripts/e2e-mesa.mjs [baseUrl]
 */
import { chromium } from 'playwright';
import { existsSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { homedir } from 'node:os';

const BASE = process.argv[2] ?? 'http://localhost:5173';
const API = process.env.VITE_API_URL ?? 'http://localhost:8080';
const SLUG = 'copa-inter-urb-2026';
// Credenciales del admin sembrado en local. Por defecto, las del seed de
// desarrollo; si el seed se lanzo con otras, exporta ADMIN_EMAIL y
// ADMIN_PASSWORD antes de ejecutar.
const EMAIL = process.env.ADMIN_EMAIL ?? 'admin@copaurb.local';
const PASSWORD = process.env.ADMIN_PASSWORD ?? 'admin-dev-2026';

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

const log = (...args) => console.log('[e2e]', ...args);

async function apiState(matchId) {
  const res = await fetch(`${API}/api/v1/tournaments/${SLUG}/matches/${matchId}`);
  const body = await res.json();
  return body.data;
}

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

  // --- Login como administrador -------------------------------------------
  await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' });
  await page.getByLabel('Correo').fill(EMAIL);
  await page.getByLabel('Contrasena').fill(PASSWORD);
  await page.getByRole('button', { name: /Entrar/ }).click();
  await page.waitForURL(`${BASE}/`, { timeout: 15000 });
  log('login ok');

  // --- Entrar en la consola ----------------------------------------------
  const matchesRes = await fetch(`${API}/api/v1/tournaments/${SLUG}/matches`);
  const matches = (await matchesRes.json()).data.matches;
  const match = matches.find((m) => m.status !== 'FINISHED') ?? matches[0];
  const matchId = match.id;
  log('partido', matchId, match.homeTeam.name, 'vs', match.awayTeam.name, match.status);

  await page.goto(`${BASE}/${SLUG}/mesa?match=${matchId}`, { waitUntil: 'networkidle' });
  await page.waitForSelector('[data-testid="sync-badge"]', { timeout: 15000 });
  log('consola cargada');

  // --- Arrancar el reloj (admin opera en ambos roles) ---------------------
  const start = page.getByRole('button', { name: 'INICIAR' });
  if (await start.count()) {
    await start.first().click();
    await page.waitForTimeout(1200);
    log('reloj arrancado');
  }

  // --- Gol con red --------------------------------------------------------
  const scoreHome = async () =>
    Number(await page.getByTestId('score-home').innerText());
  const scoreAway = async () =>
    Number(await page.getByTestId('score-away').innerText());

  const before = { home: await scoreHome(), away: await scoreAway() };
  const stateBefore = await apiState(matchId);
  const goalsBefore = stateBefore.events.filter(
    (e) => e.eventType === 'GOAL' && !e.voidedAtUtc,
  ).length;
  log('marcador inicial', before, '| goles previos en el acta', goalsBefore);

  await page.getByTestId('goal-home').click();
  await page.waitForSelector('[data-testid="player-picker"]', { timeout: 5000 });
  await page.getByTestId('dorsal-10').first().click();
  await page.waitForTimeout(1500);
  const afterOnline = { home: await scoreHome(), away: await scoreAway() };
  log('marcador tras gol con red', afterOnline);
  if (afterOnline.home !== before.home + 1) {
    throw new Error(`El gol con red no se sumo: ${before.home} -> ${afterOnline.home}`);
  }

  // --- Sin red: dos goles mas --------------------------------------------
  await context.setOffline(true);
  await page.waitForTimeout(300);
  for (let i = 0; i < 2; i++) {
    await page.getByTestId('goal-home').click();
    await page.waitForSelector('[data-testid="player-picker"]', { timeout: 5000 });
    await page.getByTestId('dorsal-10').first().click();
    await page.waitForTimeout(400);
  }
  const offlineScore = await scoreHome();
  const badge = await page.getByTestId('sync-badge').innerText();
  log('marcador offline', offlineScore, 'semaforo:', badge);
  if (offlineScore !== afterOnline.home + 2) {
    throw new Error(
      `El marcador local offline no sumo los dos goles: ${afterOnline.home} -> ${offlineScore}`,
    );
  }
  if (!/OFFLINE|SINCRONIZANDO/i.test(badge)) {
    throw new Error(`El semaforo no refleja la falta de red: ${badge}`);
  }

  // --- Vuelve la red: la cola se sincroniza ------------------------------
  await context.setOffline(false);
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  await page.waitForTimeout(4000);
  const finalScore = await scoreHome();
  const finalBadge = await page.getByTestId('sync-badge').innerText();
  log('marcador tras sincronizar', finalScore, 'semaforo:', finalBadge);

  // --- El servidor debe tener exactamente los mismos goles ---------------
  const state = await apiState(matchId);
  const goals = state.events.filter((e) => e.eventType === 'GOAL' && !e.voidedAtUtc);
  log('servidor: marcador', state.match.homeScore, '-', state.match.awayScore);
  log('servidor: goles en el acta', goals.length);

  if (state.match.homeScore !== finalScore) {
    throw new Error(
      `El marcador del servidor (${state.match.homeScore}) no coincide con la pantalla (${finalScore})`,
    );
  }
  const delta = goals.length - goalsBefore;
  if (delta !== 3) {
    throw new Error(
      `Se esperaban 3 goles nuevos en el acta y hay ${delta} (total ${goals.length}): hay duplicados o perdidos`,
    );
  }

  // --- Idempotencia: reenviar el mismo lote no duplica -------------------
  const accessToken = await page.evaluate(() => {
    const raw = localStorage.getItem('futsalpro.session');
    return raw ? (JSON.parse(raw).state?.accessToken ?? null) : null;
  });
  if (!accessToken) throw new Error('No se pudo leer el token de la sesion');

  const dup = {
    clientMutationId: crypto.randomUUID(),
    command: 'GOAL',
    operatorRole: 'EVENTS',
    deviceId: crypto.randomUUID(),
    clientOccurredAtMs: Date.now(),
    localMatchElapsedMs: 1000,
    teamId: state.match.homeTeam.id,
  };
  const syncRes = await fetch(`${API}/api/v1/mesa/matches/${matchId}/sync`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${accessToken}`,
      'X-Device-ID': dup.deviceId,
    },
    body: JSON.stringify({ mutations: [dup] }),
  });
  const syncBody = await syncRes.json();
  const firstStatus = syncBody.data.results[0].status;
  const secondRes = await fetch(`${API}/api/v1/mesa/matches/${matchId}/sync`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${accessToken}`,
      'X-Device-ID': dup.deviceId,
    },
    body: JSON.stringify({ mutations: [dup] }),
  });
  const secondBody = await secondRes.json();
  const secondStatus = secondBody.data.results[0].status;
  const duplicate = secondBody.data.results[0].duplicate;
  log('idempotencia: 1er envio', firstStatus, '| 2do envio', secondStatus, 'duplicate:', duplicate);

  const state2 = await apiState(matchId);
  const goals2 = state2.events.filter((e) => e.eventType === 'GOAL' && !e.voidedAtUtc);
  if (goals2.length !== goals.length + 1) {
    throw new Error(
      `El reenvio del mismo lote duplico o perdio el gol: ${goals.length} -> ${goals2.length}`,
    );
  }
  log('sin duplicados: el acta paso de', goals.length, 'a', goals2.length, 'con un reenvio');
  if (secondStatus !== 'APPLIED' || !duplicate) {
    throw new Error(
      `El servidor no reconocio la mutacion repetida: status=${secondStatus} duplicate=${duplicate}`,
    );
  }

  await browser.close();

  const relevantErrors = errors.filter(
    (e) => !/favicon|Failed to load resource.*50[34]|WebSocket|ws:\/\//i.test(e),
  );
  if (relevantErrors.length) {
    log('errores de consola:');
    for (const e of relevantErrors) log('  ', e);
  }

  log('OK: consola de mesa verificada con y sin red');
}

main().catch((err) => {
  console.error('[e2e] FALLO:', err.message);
  process.exit(1);
});
