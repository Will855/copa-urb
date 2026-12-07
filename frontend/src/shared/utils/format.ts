/** Formateo de fechas y textos para la interfaz. */

const DATE_TIME = new Intl.DateTimeFormat('es-AR', {
  dateStyle: 'medium',
  timeStyle: 'short',
  timeZone: undefined,
});

const DATE_ONLY = new Intl.DateTimeFormat('es-AR', {
  dateStyle: 'medium',
});

const TIME_ONLY = new Intl.DateTimeFormat('es-AR', {
  timeStyle: 'short',
});

export function formatDateTime(iso?: string | null): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '—';
  return DATE_TIME.format(d);
}

export function formatDate(iso?: string | null): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '—';
  return DATE_ONLY.format(d);
}

export function formatTime(iso?: string | null): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '—';
  return TIME_ONLY.format(d);
}

/** "hace 5 min", "en 2 h". */
export function formatRelative(iso?: string | null): string {
  if (!iso) return '—';
  const d = new Date(iso).getTime();
  if (Number.isNaN(d)) return '—';
  const diffMs = d - Date.now();
  const abs = Math.abs(diffMs);
  const rtf = new Intl.RelativeTimeFormat('es-AR', { numeric: 'auto' });

  const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ['second', 1000],
    ['minute', 60_000],
    ['hour', 3_600_000],
    ['day', 86_400_000],
  ];

  let chosen: [Intl.RelativeTimeFormatUnit, number] = units[0];
  for (const u of units) {
    if (abs >= u[1]) chosen = u;
  }
  return rtf.format(Math.round(diffMs / chosen[1]), chosen[0]);
}

/** Etiqueta de estado de torneo. */
export function tournamentStatusLabel(status: string): string {
  switch (status) {
    case 'DRAFT':
      return 'Borrador';
    case 'OPEN':
      return 'Inscripciones abiertas';
    case 'IN_PROGRESS':
      return 'En curso';
    case 'FINISHED':
      return 'Finalizado';
    default:
      return status;
  }
}

/** Etiqueta de estado de partido. */
export function matchStatusLabel(status: string): string {
  switch (status) {
    case 'SCHEDULED':
      return 'Programado';
    case 'LIVE':
      return 'En vivo';
    case 'PAUSED':
      return 'Pausado';
    case 'FINISHED':
      return 'Finalizado';
    default:
      return status;
  }
}

/** Etiqueta legible de un criterio de desempate. */
export function tiebreakerLabel(t: string): string {
  switch (t) {
    case 'GOAL_DIFF':
      return 'Diferencia de goles';
    case 'GOALS_FOR':
      return 'Goles a favor';
    case 'HEAD_TO_HEAD':
      return 'Gol directo';
    case 'FAIR_PLAY':
      return 'Juego limpio';
    default:
      return t;
  }
}

/**
 * Convierte un instante UTC a el formato de `<input type="datetime-local">`.
 *
 * El input trabaja en hora local; al guardar se convierte de nuevo a UTC.
 */
export function toDateTimeLocal(iso?: string | null): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** Instante UTC (ISO) a partir de un valor de `<input type="datetime-local">`. */
export function fromDateTimeLocal(local: string): string {
  const d = new Date(local);
  return Number.isNaN(d.getTime()) ? '' : d.toISOString();
}
