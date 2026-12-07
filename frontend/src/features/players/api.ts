import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { getPlayerEvents, getPlayers } from '@/shared/api/public';
import type { MatchEventType, PlayerStats } from '@/shared/api/types';

/** Limite maximo de pagina que acepta el backend. */
const PAGE_SIZE = 200;

/**
 * Plantilla completa del torneo.
 *
 * El endpoint pagina (maximo 200 por pagina): se piden todas las paginas
 * que haga falta para no dejar equipos a medias.
 */
export async function getAllPlayers(slug: string): Promise<PlayerStats[]> {
  const first = await getPlayers(slug, { limit: PAGE_SIZE, offset: 0 });
  const all = [...first.data.players];
  const total = first.meta?.page.total ?? all.length;

  for (let offset = all.length; offset < total; offset += PAGE_SIZE) {
    const page = await getPlayers(slug, { limit: PAGE_SIZE, offset });
    if (page.data.players.length === 0) break;
    all.push(...page.data.players);
  }

  return all;
}

export interface TeamRoster {
  teamId: string;
  teamName: string;
  players: PlayerStats[];
}

/** Agrupa la plantilla del torneo por equipo, en orden alfabetico. */
export function groupByTeam(players: PlayerStats[]): TeamRoster[] {
  const map = new Map<string, TeamRoster>();
  for (const p of players) {
    const team = map.get(p.teamId) ?? { teamId: p.teamId, teamName: p.teamName, players: [] };
    team.players.push(p);
    map.set(p.teamId, team);
  }
  return [...map.values()].sort((a, b) => a.teamName.localeCompare(b.teamName, 'es'));
}

/** Plantillas de todos los equipos del torneo. */
export function useRosters(slug: string) {
  const query = useQuery({
    queryKey: ['players', slug, 'all'],
    queryFn: () => getAllPlayers(slug),
    enabled: Boolean(slug),
  });

  const teams = useMemo(() => groupByTeam(query.data ?? []), [query.data]);

  return { teams, isLoading: query.isLoading, isError: query.isError };
}

/* ------------------------------------------------------------------ */
/* Reportes por jugador                                                */
/* ------------------------------------------------------------------ */

export interface PlayerReportEvent {
  id: string;
  eventType: MatchEventType;
  period: number;
  matchMinute: number;
  voidedAtUtc?: string | null;
}

export interface PlayerReport {
  matchId: string;
  scheduledAtUtc: string;
  homeName: string;
  awayName: string;
  homeScore: number;
  awayScore: number;
  isMvp: boolean;
  events: PlayerReportEvent[];
}

/**
 * Lo que la mesa tecnica reporto de un jugador, partido a partido.
 *
 * Es una sola peticion: el backend devuelve el acta del jugador ya agrupada
 * por partido, del mas reciente al mas antiguo.
 */
export function usePlayerReports(slug: string, player: PlayerStats | null) {
  const query = useQuery({
    queryKey: ['player-events', slug, player?.playerId],
    queryFn: () => getPlayerEvents(slug, player!.playerId),
    enabled: Boolean(slug && player),
  });

  const reports = useMemo<PlayerReport[]>(
    () =>
      (query.data?.matches ?? []).map((m) => ({
        matchId: m.matchId,
        scheduledAtUtc: m.scheduledAtUtc,
        homeName: m.homeTeam.name,
        awayName: m.awayTeam.name,
        homeScore: m.homeScore,
        awayScore: m.awayScore,
        isMvp: m.isMvp,
        events: m.events.map((e) => ({
          id: e.id,
          eventType: e.eventType,
          period: e.period,
          matchMinute: e.matchMinute,
          voidedAtUtc: e.voidedAtUtc ?? null,
        })),
      })),
    [query.data],
  );

  return { reports, loading: query.isLoading };
}
