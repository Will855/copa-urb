import 'fake-indexeddb/auto';
import { describe, expect, it } from 'vitest';
import { deriveSnapshot, mergeSnapshots } from '@/features/mesa/store';
import type { MatchSnapshot, PublicMatch } from '@/shared/api/types';

const publicMatch: PublicMatch = {
  id: 'm1',
  tournamentId: 't1',
  phase: 'REGULAR',
  scheduledAtUtc: '2026-12-04T21:00:00Z',
  status: 'LIVE',
  homeTeam: { id: 'home', name: 'Los Olivos FC' },
  awayTeam: { id: 'away', name: 'Altos del Pinar' },
  homeScore: 2,
  awayScore: 1,
  clockPeriod: 1,
  clockIsRunning: true,
  clockAccumulatedMs: 450_000,
  clockStartedAtUtc: '2026-12-03T21:57:39Z',
  stateVersion: 11,
};

const canonical: MatchSnapshot = {
  matchId: 'm1',
  tournamentId: 't1',
  status: 'LIVE',
  stateVersion: 12,
  homeTeamId: 'home',
  awayTeamId: 'away',
  homeScore: 2,
  awayScore: 1,
  homeFoulsPeriod: 3,
  awayFoulsPeriod: 5,
  homeTimeoutsPeriod: 0,
  awayTimeoutsPeriod: 1,
  mvpPlayerId: 'p9',
  clock: {
    period: 1,
    isRunning: true,
    accumulatedMs: 450_000,
    elapsedMs: 455_000,
    startedAtUtc: '2026-12-03T21:57:39Z',
    serverNowUtc: '2026-12-03T21:57:39.2Z',
  },
};

describe('deriveSnapshot', () => {
  it('deriva el marcador y el reloj del acta publica', () => {
    const s = deriveSnapshot(publicMatch);
    expect(s.homeScore).toBe(2);
    expect(s.awayScore).toBe(1);
    expect(s.clock.isRunning).toBe(true);
    expect(s.clock.accumulatedMs).toBe(450_000);
    expect(s.homeTeamId).toBe('home');
  });
});

describe('mergeSnapshots', () => {
  it('usa el derivado cuando no hay canonico', () => {
    const merged = mergeSnapshots(null, deriveSnapshot(publicMatch));
    expect(merged?.homeScore).toBe(2);
  });

  it('usa el canonico cuando no hay derivado', () => {
    const merged = mergeSnapshots(canonical, null);
    expect(merged?.homeFoulsPeriod).toBe(3);
  });

  it('el canonico aporta faltas, timeouts y MVP', () => {
    const merged = mergeSnapshots(canonical, deriveSnapshot(publicMatch));
    expect(merged?.homeFoulsPeriod).toBe(3);
    expect(merged?.awayTimeoutsPeriod).toBe(1);
    expect(merged?.mvpPlayerId).toBe('p9');
  });

  it('el snapshot mas nuevo manda en el marcador', () => {
    // El canonico es mas viejo: manda el derivado.
    const derived = { ...deriveSnapshot(publicMatch), homeScore: 5, stateVersion: 20 };
    expect(mergeSnapshots(canonical, derived)?.homeScore).toBe(5);

    // El canonico es mas nuevo (por ejemplo tras un comando): manda el canonico.
    const fresh = { ...canonical, homeScore: 7, stateVersion: 30 };
    expect(mergeSnapshots(fresh, deriveSnapshot(publicMatch))?.homeScore).toBe(7);
  });

  it('conserva la version de estado mas alta', () => {
    const merged = mergeSnapshots(canonical, deriveSnapshot(publicMatch));
    expect(merged?.stateVersion).toBe(12);
  });
});
