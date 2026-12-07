import { useMemo } from 'react';
import { baseSnapshot, useMesaStore } from '@/features/mesa/store';
import { buildActa, type ActaEntry } from '@/features/mesa/acta';
import { applyOverlay } from '@/shared/offline/overlay';
import { useClockSkew } from '@/shared/store/clock';
import type { MatchSnapshot } from '@/shared/api/types';

/**
 * Snapshot local del partido: el del servidor mas la cola offline.
 *
 * Es lo que ve el operador. El overlay se recalcula en cada cambio de la
 * cola, de modo que un gol registrado sin red se ve al instante.
 */
export function useLocalSnapshot(): MatchSnapshot {
  const serverSnapshot = useMesaStore((s) => s.serverSnapshot);
  const pending = useMesaStore((s) => s.pending);
  const rules = useMesaStore((s) => s.rules);
  const clockSkewMs = useClockSkew((s) => s.skewMs);

  return useMemo(() => {
    const base = baseSnapshot(serverSnapshot);
    if (pending.length === 0) return base;
    return applyOverlay(base, pending, {
      clockSkewMs,
      clockType: rules.clockType,
      halfDurationMinutes: rules.halfDurationMinutes,
    });
  }, [serverSnapshot, pending, rules, clockSkewMs]);
}

/** Acta en vivo: eventos del servidor mas los pendientes del dispositivo. */
export function useActa(): ActaEntry[] {
  const events = useMesaStore((s) => s.events);
  const pending = useMesaStore((s) => s.pending);
  const snapshot = useMesaStore((s) => s.serverSnapshot);
  const homeTeamName = useMesaStore((s) => s.homeTeamName);
  const awayTeamName = useMesaStore((s) => s.awayTeamName);

  return useMemo(
    () =>
      buildActa({
        serverEvents: events,
        pending,
        homeTeamId: snapshot?.homeTeamId ?? '',
        awayTeamId: snapshot?.awayTeamId ?? '',
        homeTeamName,
        awayTeamName,
      }),
    [events, pending, snapshot, homeTeamName, awayTeamName],
  );
}

/** Numero de mutaciones pendientes de enviar. */
export function usePendingCount(): number {
  return useMesaStore((s) => s.pending.length);
}
