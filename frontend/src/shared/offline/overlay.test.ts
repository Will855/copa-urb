import { describe, expect, it } from 'vitest';
import { applyOverlay } from '@/shared/offline/overlay';
import type { MatchSnapshot } from '@/shared/api/types';
import type { OutboxMutation } from '@/shared/offline/db';

const base: MatchSnapshot = {
  matchId: 'm1',
  tournamentId: 't1',
  status: 'LIVE',
  stateVersion: 3,
  homeTeamId: 'home',
  awayTeamId: 'away',
  homeScore: 0,
  awayScore: 0,
  homeFoulsPeriod: 0,
  awayFoulsPeriod: 0,
  homeTimeoutsPeriod: 0,
  awayTimeoutsPeriod: 0,
  clock: {
    period: 1,
    isRunning: false,
    accumulatedMs: 0,
    elapsedMs: 0,
    serverNowUtc: '2026-12-03T21:57:39Z',
  },
};

const ctx = { clockSkewMs: 0, clockType: 'STOPPAGE' as const, halfDurationMinutes: 15 };

function mutation(partial: Partial<OutboxMutation>): OutboxMutation {
  return {
    sequenceNum: 1,
    clientMutationId: 'mid-1',
    matchId: 'm1',
    deviceId: 'dev-1',
    operatorRole: 'EVENTS',
    commandType: 'GOAL',
    payload: {},
    clientOccurredAtMs: 1_700_000_000_000,
    localElapsedMs: 0,
    status: 'PENDING',
    retryCount: 0,
    createdAtMs: 1_700_000_000_000,
    ...partial,
  };
}

describe('applyOverlay', () => {
  it('suma el gol del equipo correcto', () => {
    const result = applyOverlay(
      base,
      [mutation({ commandType: 'GOAL', payload: { eventType: 'GOAL', teamId: 'away' } })],
      ctx,
    );
    expect(result.homeScore).toBe(0);
    expect(result.awayScore).toBe(1);
  });

  it('acumula faltas por equipo', () => {
    const result = applyOverlay(
      base,
      [
        mutation({ commandType: 'FOUL', payload: { eventType: 'FOUL', teamId: 'home' } }),
        mutation({
          clientMutationId: 'mid-2',
          commandType: 'FOUL',
          payload: { eventType: 'FOUL', teamId: 'home' },
        }),
      ],
      ctx,
    );
    expect(result.homeFoulsPeriod).toBe(2);
  });

  it('con reloj de parada, la falta detiene el reloj', () => {
    const running: MatchSnapshot = {
      ...base,
      clock: {
        ...base.clock,
        isRunning: true,
        accumulatedMs: 60_000,
        startedAtUtc: new Date(1_700_000_000_000).toISOString(),
      },
    };
    const result = applyOverlay(
      running,
      [
        mutation({
          commandType: 'FOUL',
          payload: { eventType: 'FOUL', teamId: 'home' },
          clientOccurredAtMs: 1_700_000_010_000,
        }),
      ],
      { ...ctx, clockType: 'STOPPAGE' },
    );
    expect(result.clock.isRunning).toBe(false);
    expect(result.clock.accumulatedMs).toBe(60_000 + 10_000);
  });

  it('con reloj cronometrado, la falta no detiene el reloj', () => {
    const running: MatchSnapshot = {
      ...base,
      clock: {
        ...base.clock,
        isRunning: true,
        accumulatedMs: 60_000,
        startedAtUtc: new Date(1_700_000_000_000).toISOString(),
      },
    };
    const result = applyOverlay(
      running,
      [mutation({ commandType: 'FOUL', payload: { eventType: 'FOUL', teamId: 'home' } })],
      { ...ctx, clockType: 'RUNNING' },
    );
    expect(result.clock.isRunning).toBe(true);
  });

  it('aplica los comandos en el orden de la cola', () => {
    const result = applyOverlay(
      base,
      [
        mutation({ commandType: 'GOAL', payload: { eventType: 'GOAL', teamId: 'home' } }),
        mutation({
          clientMutationId: 'mid-2',
          commandType: 'GOAL',
          payload: { eventType: 'GOAL', teamId: 'home' },
        }),
        mutation({
          clientMutationId: 'mid-3',
          commandType: 'UNDO',
          payload: { eventType: 'GOAL', teamId: 'home' },
        }),
      ],
      ctx,
    );
    expect(result.homeScore).toBe(1);
  });

  it('el cambio de periodo reinicia el reloj', () => {
    const running: MatchSnapshot = {
      ...base,
      clock: { ...base.clock, period: 1, isRunning: true, accumulatedMs: 500_000 },
    };
    const result = applyOverlay(running, [mutation({ commandType: 'SWITCH_PERIOD' })], ctx);
    expect(result.clock.period).toBe(2);
    expect(result.clock.accumulatedMs).toBe(0);
    expect(result.clock.isRunning).toBe(false);
  });

  it('finalizar cierra el partido', () => {
    const result = applyOverlay(
      base,
      [mutation({ commandType: 'FINISH', payload: { mvpPlayerId: 'p1' } })],
      ctx,
    );
    expect(result.status).toBe('FINISHED');
    expect(result.mvpPlayerId).toBe('p1');
  });

  it('no muta el snapshot base', () => {
    applyOverlay(base, [mutation({ commandType: 'GOAL', payload: { teamId: 'home' } })], ctx);
    expect(base.homeScore).toBe(0);
  });
});
