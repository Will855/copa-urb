import type { PlayerStats } from '@/shared/api/types';

/**
 * Formacion 1-2-2 de futsal: portero, dos fijos y dos alas.
 *
 * La API no informa la posicion de cada jugador, asi que la alineacion se
 * deriva de lo que si expone: `isGoalkeeper`, `isSuspended`, los partidos
 * jugados y el dorsal. Es una SUGERENCIA de formacion, no una alineacion
 * oficial: el unico dato duro es quien es portero.
 */
export type SlotRole = 'GK' | 'DEF' | 'FWD';

export interface LineupSlot {
  id: string;
  role: SlotRole;
  /** Nombre de la posicion en la cancha. */
  label: string;
  /** Centro del jugador en coordenadas de cancha (10 unidades = 1 metro). */
  cx: number;
  cy: number;
  player: PlayerStats | null;
}

export interface TeamLineup {
  starters: LineupSlot[];
  bench: PlayerStats[];
}

/** Cancha de 20 x 40 metros, en unidades de 10 por metro. */
export const COURT_WIDTH = 200;
export const COURT_LENGTH = 400;

/**
 * Posiciones de la formacion, con la direccion de ataque hacia arriba
 * (hacia la porteria rival).
 */
const SLOTS: Omit<LineupSlot, 'player'>[] = [
  { id: 'GK', role: 'GK', label: 'Portero', cx: 100, cy: 352 },
  { id: 'DEF-L', role: 'DEF', label: 'Fijo', cx: 60, cy: 236 },
  { id: 'DEF-R', role: 'DEF', label: 'Fijo', cx: 140, cy: 236 },
  { id: 'FWD-L', role: 'FWD', label: 'Ala', cx: 60, cy: 118 },
  { id: 'FWD-R', role: 'FWD', label: 'Ala', cx: 140, cy: 118 },
];

/**
 * Orden de la plantilla: primero los que mas han jugado y, a igualdad,
 * por dorsal. El nombre desempata para que el orden sea siempre el mismo.
 */
export function comparePlayers(a: PlayerStats, b: PlayerStats): number {
  if (a.matchesPlayed !== b.matchesPlayed) return b.matchesPlayed - a.matchesPlayed;
  if (a.jerseyNumber !== b.jerseyNumber) return a.jerseyNumber - b.jerseyNumber;
  return a.fullName.localeCompare(b.fullName, 'es');
}

/**
 * Arma la alineacion de un equipo.
 *
 * Reglas:
 *  - Un jugador suspendido no entra en la cancha: queda en la fila de
 *    suplentes con su marca.
 *  - El portero es el primer `isGoalkeeper` disponible. Si no hay ninguno
 *    marcado, la posicion queda vacia.
 *  - Los cuatro de campo son los primeros disponibles por orden de
 *    `comparePlayers`: dos como fijos y dos como alas.
 */
export function buildLineup(roster: PlayerStats[]): TeamLineup {
  const sorted = [...roster].sort(comparePlayers);
  const available = sorted.filter((p) => !p.isSuspended);

  const goalkeeper = available.find((p) => p.isGoalkeeper) ?? null;
  const outfield = available.filter((p) => !p.isGoalkeeper);
  const starters = outfield.slice(0, 4);

  const starterIds = new Set(starters.map((p) => p.playerId));
  if (goalkeeper) starterIds.add(goalkeeper.playerId);

  const bench = sorted.filter((p) => !starterIds.has(p.playerId));

  // Con un solo fijo o un solo ala, se centra en la linea.
  const defFilled = starters.slice(0, 2).length;
  const fwdFilled = starters.slice(2, 4).length;

  const starters2 = SLOTS.map((slot, index) => {
    let player: PlayerStats | null = null;
    if (slot.role === 'GK') {
      player = goalkeeper;
    } else {
      player = starters[index - 1] ?? null;
    }

    let cx = slot.cx;
    if (slot.role === 'DEF' && defFilled === 1) cx = 100;
    if (slot.role === 'FWD' && fwdFilled === 1) cx = 100;

    return { ...slot, cx, player };
  });

  return { starters: starters2, bench };
}
