import type { ClockType, MatchSnapshot } from '@/shared/api/types';
import type { OutboxMutation } from '@/shared/offline/db';

export interface OverlayContext {
  /** Desfase del reloj del dispositivo frente al servidor, en ms. */
  clockSkewMs: number;
  clockType: ClockType;
  halfDurationMinutes: number;
}

/**
 * Simula localmente el efecto de un comando de mesa.
 *
 * Se usa para el reloj (arrancar/parar/periodo) y para los contadores.
 * Los valores de referencia son los del servidor; el resultado es una copia.
 */
function applyCommand(
  snapshot: MatchSnapshot,
  mutation: OutboxMutation,
  ctx: OverlayContext,
): MatchSnapshot {
  const next: MatchSnapshot = {
    ...snapshot,
    clock: { ...snapshot.clock },
  };
  const p = mutation.payload as {
    teamId?: string;
    eventType?: string;
    playerId?: string;
    mvpPlayerId?: string;
    eventId?: string;
  };

  const isHome = p.teamId !== undefined && p.teamId === snapshot.homeTeamId;
  const isAway = p.teamId !== undefined && p.teamId === snapshot.awayTeamId;

  /** Detiene el reloj como lo haria el servidor con clockType STOPPAGE. */
  const pauseClock = () => {
    if (!next.clock.isRunning) return;
    const startedAt = next.clock.startedAtUtc
      ? new Date(next.clock.startedAtUtc).getTime()
      : NaN;
    if (!Number.isNaN(startedAt)) {
      next.clock.accumulatedMs += Math.max(
        0,
        mutation.clientOccurredAtMs + ctx.clockSkewMs - startedAt,
      );
    }
    next.clock.isRunning = false;
    next.clock.startedAtUtc = undefined;
  };

  switch (mutation.commandType) {
    case 'GOAL': {
      if (isHome) next.homeScore += 1;
      else if (isAway) next.awayScore += 1;
      break;
    }
    case 'FOUL': {
      if (isHome) next.homeFoulsPeriod += 1;
      else if (isAway) next.awayFoulsPeriod += 1;
      // Con reloj de parada, una falta detiene el reloj en la misma
      // transaccion: el frontend solo tiene que reflejarlo.
      if (ctx.clockType === 'STOPPAGE') pauseClock();
      break;
    }
    case 'YELLOW':
    case 'RED': {
      break;
    }
    case 'START': {
      if (!next.clock.isRunning) {
        next.clock.isRunning = true;
        next.clock.startedAtUtc = new Date(
          mutation.clientOccurredAtMs + ctx.clockSkewMs,
        ).toISOString();
      }
      break;
    }
    case 'PAUSE': {
      pauseClock();
      break;
    }
    case 'TIMEOUT': {
      if (isHome) next.homeTimeoutsPeriod += 1;
      else if (isAway) next.awayTimeoutsPeriod += 1;
      if (ctx.clockType === 'STOPPAGE') pauseClock();
      break;
    }
    case 'SWITCH_PERIOD': {
      next.clock.period += 1;
      next.clock.accumulatedMs = 0;
      next.clock.elapsedMs = 0;
      next.clock.isRunning = false;
      next.clock.startedAtUtc = undefined;
      break;
    }
    case 'FINISH': {
      next.status = 'FINISHED';
      next.clock.isRunning = false;
      if (p.mvpPlayerId) next.mvpPlayerId = p.mvpPlayerId;
      break;
    }
    case 'UNDO': {
      // El deshacer solo se permite sobre eventos ya sincronizados: el
      // comando lleva el tipo de evento original para compensar el marcador.
      if (p.eventType === 'GOAL') {
        if (isHome) next.homeScore = Math.max(0, next.homeScore - 1);
        else if (isAway) next.awayScore = Math.max(0, next.awayScore - 1);
      } else if (p.eventType === 'FOUL') {
        if (isHome) next.homeFoulsPeriod = Math.max(0, next.homeFoulsPeriod - 1);
        else if (isAway) next.awayFoulsPeriod = Math.max(0, next.awayFoulsPeriod - 1);
      }
      break;
    }
    default:
      break;
  }

  return next;
}

/**
 * Aplica la cola pendiente sobre el snapshot del servidor.
 *
 * El resultado es el estado que ve el operador: el del servidor mas todo
 * lo que todavia no ha salido del dispositivo.
 */
export function applyOverlay(
  base: MatchSnapshot,
  mutations: OutboxMutation[],
  ctx: OverlayContext,
): MatchSnapshot {
  return mutations.reduce((acc, m) => applyCommand(acc, m, ctx), base);
}
