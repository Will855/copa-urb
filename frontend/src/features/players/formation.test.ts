import { describe, expect, it } from 'vitest';
import { buildLineup, comparePlayers } from '@/features/players/formation';
import type { PlayerStats } from '@/shared/api/types';

function player(partial: Partial<PlayerStats> & { jerseyNumber: number; fullName: string }): PlayerStats {
  return {
    playerId: `p-${partial.jerseyNumber}-${partial.fullName}`,
    teamId: 'team-1',
    teamName: 'Los Olivos FC',
    matchesPlayed: 0,
    goals: 0,
    yellowCards: 0,
    redCards: 0,
    mvps: 0,
    goalsConceded: 0,
    isGoalkeeper: false,
    isCaptain: false,
    isSuspended: false,
    ...partial,
  };
}

const roster: PlayerStats[] = [
  player({ jerseyNumber: 10, fullName: 'Capitan Carlos Mendez', isCaptain: true }),
  player({ jerseyNumber: 1, fullName: 'Portero Carlos Mendez', isGoalkeeper: true }),
  player({ jerseyNumber: 4, fullName: 'Defensa 1 Carlos Mendez' }),
  player({ jerseyNumber: 5, fullName: 'Defensa 2 Carlos Mendez' }),
  player({ jerseyNumber: 6, fullName: 'Medio Carlos Mendez' }),
  player({ jerseyNumber: 7, fullName: 'Delantero Carlos Mendez' }),
  player({ jerseyNumber: 8, fullName: 'Suplente Carlos Mendez' }),
];

describe('comparePlayers', () => {
  it('ordena por partidos jugados, de mayor a menor', () => {
    const a = player({ jerseyNumber: 9, fullName: 'A', matchesPlayed: 1 });
    const b = player({ jerseyNumber: 2, fullName: 'B', matchesPlayed: 5 });
    expect([a, b].sort(comparePlayers)[0]).toBe(b);
  });

  it('a igualdad de partidos, ordena por dorsal', () => {
    const a = player({ jerseyNumber: 9, fullName: 'A' });
    const b = player({ jerseyNumber: 2, fullName: 'B' });
    expect([a, b].sort(comparePlayers)[0]).toBe(b);
  });
});

describe('buildLineup', () => {
  it('pone al portero en su posicion y a cuatro de campo', () => {
    const lineup = buildLineup(roster);
    expect(lineup.starters).toHaveLength(5);
    expect(lineup.starters[0].player?.isGoalkeeper).toBe(true);
    expect(lineup.starters.slice(1).every((s) => s.player && !s.player.isGoalkeeper)).toBe(true);
  });

  it('manda a los dos dorsales mas bajos a la linea de fijos', () => {
    const lineup = buildLineup(roster);
    const def = lineup.starters.filter((s) => s.role === 'DEF').map((s) => s.player?.jerseyNumber);
    const fwd = lineup.starters.filter((s) => s.role === 'FWD').map((s) => s.player?.jerseyNumber);
    expect(def).toEqual([4, 5]);
    expect(fwd).toEqual([6, 7]);
  });

  it('deja en suplentes al resto de la plantilla', () => {
    const lineup = buildLineup(roster);
    expect(lineup.bench.map((p) => p.jerseyNumber)).toEqual([8, 10]);
  });

  it('no alinea a un jugador suspendido', () => {
    const lineup = buildLineup([
      ...roster.slice(0, 6),
      player({ jerseyNumber: 8, fullName: 'Suplente', isSuspended: true }),
    ]);
    const onPitch = lineup.starters.map((s) => s.player?.playerId);
    expect(onPitch).not.toContain('p-8-Suplente');
    expect(lineup.bench.some((p) => p.jerseyNumber === 8 && p.isSuspended)).toBe(true);
  });

  it('un suspendido en la linea titular se corre a la banca', () => {
    const lineup = buildLineup(
      roster.map((p) => (p.jerseyNumber === 4 ? { ...p, isSuspended: true } : p)),
    );
    const def = lineup.starters.filter((s) => s.role === 'DEF').map((s) => s.player?.jerseyNumber);
    expect(def).toEqual([5, 6]);
    expect(lineup.bench.some((p) => p.jerseyNumber === 4)).toBe(true);
  });

  it('sin portero marcado, la posicion queda vacia', () => {
    const lineup = buildLineup(roster.filter((p) => !p.isGoalkeeper));
    expect(lineup.starters[0].player).toBeNull();
    expect(lineup.starters.filter((s) => s.player)).toHaveLength(4);
  });

  it('con un solo jugador de campo, lo centra en la linea de fijos', () => {
    const lineup = buildLineup([
      player({ jerseyNumber: 1, fullName: 'Portero', isGoalkeeper: true }),
      player({ jerseyNumber: 4, fullName: 'Defensa' }),
    ]);
    const def = lineup.starters.find((s) => s.id === 'DEF-L');
    expect(def?.player?.jerseyNumber).toBe(4);
    expect(def?.cx).toBe(100);
    expect(lineup.starters.find((s) => s.id === 'DEF-R')?.player).toBeNull();
    expect(lineup.starters.find((s) => s.id === 'FWD-L')?.player).toBeNull();
  });

  it('con tres jugadores de campo, el ala queda centrada', () => {
    const lineup = buildLineup([
      player({ jerseyNumber: 1, fullName: 'Portero', isGoalkeeper: true }),
      player({ jerseyNumber: 4, fullName: 'Defensa' }),
      player({ jerseyNumber: 5, fullName: 'Defensa 2' }),
      player({ jerseyNumber: 7, fullName: 'Delantero' }),
    ]);
    const fwd = lineup.starters.find((s) => s.id === 'FWD-L');
    expect(fwd?.player?.jerseyNumber).toBe(7);
    expect(fwd?.cx).toBe(100);
    expect(lineup.starters.find((s) => s.id === 'FWD-R')?.player).toBeNull();
  });

  it('con las dos lineas completas, mantiene las dos posiciones', () => {
    const lineup = buildLineup([
      player({ jerseyNumber: 1, fullName: 'Portero', isGoalkeeper: true }),
      player({ jerseyNumber: 4, fullName: 'Defensa' }),
      player({ jerseyNumber: 6, fullName: 'Medio' }),
      player({ jerseyNumber: 7, fullName: 'Delantero' }),
      player({ jerseyNumber: 9, fullName: 'Otro' }),
    ]);
    const def = lineup.starters.filter((s) => s.role === 'DEF');
    expect(def.map((s) => s.player?.jerseyNumber)).toEqual([4, 6]);
    expect(def.every((s) => s.cx === 60 || s.cx === 140)).toBe(true);
  });

  it('no modifica la plantilla original', () => {
    const before = [...roster];
    buildLineup(roster);
    expect(roster).toEqual(before);
  });

  it('una plantilla vacia da cinco huecos y sin suplentes', () => {
    const lineup = buildLineup([]);
    expect(lineup.starters).toHaveLength(5);
    expect(lineup.starters.every((s) => s.player === null)).toBe(true);
    expect(lineup.bench).toEqual([]);
  });

  it('un segundo portero queda en suplentes', () => {
    const lineup = buildLineup([
      player({ jerseyNumber: 1, fullName: 'Portero A', isGoalkeeper: true }),
      player({ jerseyNumber: 13, fullName: 'Portero B', isGoalkeeper: true }),
      ...roster.slice(2, 6),
    ]);
    expect(lineup.starters[0].player?.fullName).toBe('Portero A');
    expect(lineup.bench.map((p) => p.fullName)).toContain('Portero B');
  });
});
