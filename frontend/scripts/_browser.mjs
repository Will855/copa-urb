/**
 * Utilidad compartida por los scripts de Playwright.
 *
 * Lanza Chromium usando el binario que ya este en la cache de Playwright
 * (`~/.cache/ms-playwright`), de modo que no hace falta descargar nada.
 */
import { chromium } from 'playwright';
import { existsSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { homedir } from 'node:os';

export function findChromium() {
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

export function launch() {
  return chromium.launch({
    headless: true,
    executablePath: findChromium(),
    args: ['--no-sandbox'],
  });
}
