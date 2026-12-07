import type { MatchEventType, PublicMatchEvent } from '@/shared/api/types';
import type { OutboxMutation } from '@/shared/offline/db';

/**
 * Entrada del acta en vivo.
 *
 * Unifica los eventos que ya estan en el servidor con los que todavia
 * viven en la cola offline del dispositivo.
 */
export interface ActaEntry {
  /** `eventId` del servidor o `clientMutationId` de un evento local. */
  id: string;
  eventType: MatchEventType;
  teamId?: string;
  teamName: string;
  playerId?: string;
  playerName?: string;
  period: number;
  matchMinute: number;
  elapsedMsInPeriod: number;
  occurredAtUtc: string;
  voidedAtUtc?: string | null;
  /** Todavia no ha salido del dispositivo. */
  pending: boolean;
  /** Se puede deshacer (evento ya sincronizado y no anulado). */
  canUndo: boolean;
}

const PENDING_EVENT_TYPES: MatchEventType[] = ['GOAL', 'FOUL', 'YELLOW', 'RED'];

/**
 * Construye el acta visible: eventos del servidor + pendientes locales.
 *
 * Los eventos anulados NO se ocultan: se muestran tachados, porque el
 * "Deshacer" deja rastro de auditoria.
 */
export function buildActa(params: {
  serverEvents: PublicMatchEvent[];
  pending: OutboxMutation[];
  homeTeamId: string;
  awayTeamId: string;
  homeTeamName: string;
  awayTeamName: string;
  playerNames?: Record<string, string>;
}): ActaEntry[] {
  const { serverEvents, pending, homeTeamId, awayTeamId, homeTeamName, awayTeamName } = params;

  const teamName = (teamId?: string) => {
    if (!teamId) return '';
    if (teamId === homeTeamId) return homeTeamName;
    if (teamId === awayTeamId) return awayTeamName;
    return '';
  };

  const fromServer: ActaEntry[] = serverEvents.map((e) => ({
    id: e.id,
    eventType: e.eventType,
    teamId: e.teamId,
    teamName: e.teamName || teamName(e.teamId),
    playerId: e.playerId,
    playerName: e.playerId ? params.playerNames?.[e.playerId] : undefined,
    period: e.period,
    matchMinute: e.matchMinute,
    elapsedMsInPeriod: e.elapsedMsInPeriod,
    occurredAtUtc: e.occurredAtUtc,
    voidedAtUtc: e.voidedAtUtc ?? null,
    pending: false,
    canUndo: !e.voidedAtUtc,
  }));

  const fromPending: ActaEntry[] = pending
    .filter((m) => PENDING_EVENT_TYPES.includes(m.commandType as MatchEventType))
    .map((m) => ({
      id: m.clientMutationId,
      eventType: m.commandType as MatchEventType,
      teamId: m.payload.teamId as string | undefined,
      teamName: teamName(m.payload.teamId as string | undefined),
      playerId: m.payload.playerId as string | undefined,
      playerName: undefined,
      period: 1,
      matchMinute: Math.floor(m.localElapsedMs / 60000) + 1,
      elapsedMsInPeriod: m.localElapsedMs,
      occurredAtUtc: new Date(m.clientOccurredAtMs).toISOString(),
      voidedAtUtc: null,
      pending: true,
      canUndo: true,
    }));

  const all = [...fromServer, ...fromPending];
  all.sort((a, b) => {
    const ta = new Date(a.occurredAtUtc).getTime();
    const tb = new Date(b.occurredAtUtc).getTime();
    if (ta !== tb) return tb - ta;
    return a.id.localeCompare(b.id);
  });
  return all;
}

/** Texto corto del tipo de evento, para el acta. */
export const EVENT_LABEL: Record<MatchEventType, string> = {
  GOAL: 'Gol',
  FOUL: 'Falta',
  YELLOW: 'Amarilla',
  RED: 'Roja',
};
