/**
 * Aritmetica del reloj de partido.
 *
 * El servidor NO guarda un contador: guarda transiciones (arrancado,
 * pausado, acumulado). El tiempo mostrado se deriva, siempre, de la
 * combinacion `accumulatedMs` + `startedAtUtc` + desfase contra el reloj
 * del servidor.
 */

export interface ClockState {
  isRunning: boolean;
  /** Tiempo ya consumido antes del ultimo arranque, en ms. */
  accumulatedMs: number;
  /** Instante (ISO) en que arranco el tramo actual. */
  startedAtUtc?: string | null;
  /** Desfase del reloj del dispositivo frente al servidor, en ms. */
  clockSkewMs?: number;
}

/**
 * Tiempo de juego en milisegundos.
 *
 * Es una funcion pura: la misma entrada da siempre la misma salida, lo que
 * permite probarla sin reloj ni red.
 */
export function deriveElapsedMs(
  clock: ClockState,
  nowMs: number = Date.now(),
): number {
  if (!clock.isRunning) return clock.accumulatedMs;
  if (!clock.startedAtUtc) return clock.accumulatedMs;

  const startedAt = new Date(clock.startedAtUtc).getTime();
  if (Number.isNaN(startedAt)) return clock.accumulatedMs;

  const delta = nowMs + (clock.clockSkewMs ?? 0) - startedAt;
  // Una reloj de dispositivo en el futuro daria un delta negativo: se
  // acota a cero para no mostrar tiempos negativos.
  return clock.accumulatedMs + Math.max(0, delta);
}

/** Formatea milisegundos como `MM:SS` (o `H:MM:SS` si pasa de una hora). */
export function formatElapsed(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000));
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = total % 60;
  const mm = String(minutes).padStart(2, '0');
  const ss = String(seconds).padStart(2, '0');
  return hours > 0 ? `${hours}:${mm}:${ss}` : `${mm}:${ss}`;
}

/** Minuto de partido (1-based) a partir del tiempo transcurrido. */
export function minuteOf(elapsedMs: number): number {
  return Math.floor(elapsedMs / 60000) + 1;
}

/** Etiqueta del periodo, como la usa el backend en el hero. */
export function periodLabel(period: number): string {
  return period === 2 ? '2° Tiempo' : '1° Tiempo';
}
