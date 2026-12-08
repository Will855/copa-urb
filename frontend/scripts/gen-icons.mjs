/**
 * Genera los iconos PNG del PWA sin dependencias externas.
 *
 * Dibuja un fondo verde oscuro con un circulo emerald (el balon) y lo
 * guarda como PNG mediante zlib (modulo nativo de Node).
 *
 * Uso: node scripts/gen-icons.mjs
 */
import { deflateSync } from 'node:zlib';
import { mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const outDir = resolve(here, '..', 'public', 'icons');
mkdirSync(outDir, { recursive: true });

const CRC_TABLE = (() => {
  const table = new Int32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    table[n] = c;
  }
  return table;
})();

function crc32(buf) {
  let c = -1;
  for (let i = 0; i < buf.length; i++) c = CRC_TABLE[(c ^ buf[i]) & 0xff] ^ (c >>> 8);
  return (c ^ -1) >>> 0;
}

function chunk(type, data) {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length);
  const body = Buffer.concat([Buffer.from(type, 'ascii'), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([len, body, crc]);
}

function png(size, pixels) {
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(size, 0);
  ihdr.writeUInt32BE(size, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 6; // RGBA
  const raw = Buffer.alloc((size * 4 + 1) * size);
  for (let y = 0; y < size; y++) {
    const rowStart = y * (size * 4 + 1);
    raw[rowStart] = 0; // filtro none
    pixels.copy(raw, rowStart + 1, y * size * 4, (y + 1) * size * 4);
  }
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk('IHDR', ihdr),
    chunk('IDAT', deflateSync(raw, { level: 9 })),
    chunk('IEND', Buffer.alloc(0)),
  ]);
}

function render(size) {
  const pixels = Buffer.alloc(size * size * 4);
  const cx = size / 2;
  const cy = size / 2;
  const r = size * 0.32;

  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      const i = (y * size + x) * 4;
      const dx = x - cx;
      const dy = y - cy;
      const d = Math.sqrt(dx * dx + dy * dy);

      // Fondo: verde muy oscuro con degradado radial suave.
      const vignette = Math.min(1, d / (size * 0.75));
      let r0 = Math.round(11 + vignette * 8);
      let g0 = Math.round(20 + vignette * 10);
      let b0 = Math.round(16 + vignette * 8);

      // Balon: circulo con el verde de marca (#62a87c) y un borde claro.
      if (d <= r) {
        const t = d / r;
        r0 = Math.round(98 + t * 10);
        g0 = Math.round(168 - t * 40);
        b0 = Math.round(124 - t * 30);
      }
      if (d > r && d <= r * 1.08) {
        r0 = 166;
        g0 = 229;
        b0 = 168;
      }
      // Pentagono central (marca del balon).
      const pent = Math.abs(dx) * 0.9 + Math.abs(dy) * 1.5;
      if (d < r * 0.42 && pent < r * 0.55) {
        r0 = 6;
        g0 = 20;
        b0 = 16;
      }

      pixels[i] = r0;
      pixels[i + 1] = g0;
      pixels[i + 2] = b0;
      pixels[i + 3] = 255;
    }
  }
  return pixels;
}

for (const size of [192, 512]) {
  const file = resolve(outDir, `icon-${size}.png`);
  writeFileSync(file, png(size, render(size)));
  console.log(`escrito ${file}`);
}
