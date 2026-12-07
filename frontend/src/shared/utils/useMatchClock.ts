import { useEffect, useMemo, useState } from 'react';
import { deriveElapsedMs, formatElapsed, type ClockState } from '@/shared/utils/clock';

export interface LiveClock {
  elapsedMs: number;
  display: string;
  minute: number;
}

/**
 * Hook del reloj de partido.
 *
 * Monta su propio `setInterval` de 250 ms, por lo que SOLO debe usarse en
 * un componente hoja (el marcador). Si vive en un componente padre, toda
 * la consola se re-renderiza 4 veces por segundo y los botones tactiles
 * se sienten lentos.
 */
export function useMatchClock(clock: ClockState): LiveClock {
  const { isRunning, accumulatedMs, startedAtUtc, clockSkewMs = 0 } = clock;

  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    // Con el reloj parado no hay nada que recalcular: se evita el timer.
    if (!isRunning) {
      setNow(Date.now());
      return;
    }
    setNow(Date.now());
    const id = window.setInterval(() => setNow(Date.now()), 250);
    return () => window.clearInterval(id);
  }, [isRunning]);

  return useMemo(() => {
    const elapsedMs = deriveElapsedMs(
      { isRunning, accumulatedMs, startedAtUtc, clockSkewMs },
      now,
    );
    return {
      elapsedMs,
      display: formatElapsed(elapsedMs),
      minute: Math.floor(elapsedMs / 60000) + 1,
    };
  }, [isRunning, accumulatedMs, startedAtUtc, clockSkewMs, now]);
}
