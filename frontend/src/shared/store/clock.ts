import { create } from 'zustand';
import { getServerTime } from '@/shared/api/public';
import { readSyncMeta, SYNC_KEYS, writeSyncMeta } from '@/shared/offline/db';

interface ClockSkewState {
  /** `servidor - dispositivo`, en ms. Positivo: el dispositivo va atrasado. */
  skewMs: number;
  /** Ultima medicion exitosa, epoch ms. */
  measuredAtMs: number | null;
  setSkew: (skewMs: number) => void;
  measure: () => Promise<number>;
}

/**
 * Desfase entre el reloj del dispositivo y el del servidor.
 *
 * Sin esta correccion, una tablet con el reloj desajustado muestra un
 * minuto equivocado en el marcador. Se mide al iniciar sesion y cada vez
 * que se reconecta el WebSocket.
 */
export const useClockSkew = create<ClockSkewState>()((set, get) => ({
  skewMs: 0,
  measuredAtMs: null,

  setSkew: (skewMs) => set({ skewMs }),

  measure: async () => {
    const t0 = Date.now();
    try {
      const server = await getServerTime();
      const t1 = Date.now();
      // Estimacion al estilo NTP: el reloj del servidor se situa, dentro
      // del viaje de ida y vuelta, en el punto medio de la latencia.
      const localAtServerMoment = (t0 + t1) / 2;
      const skew = server.unix_ms - localAtServerMoment;
      set({ skewMs: skew, measuredAtMs: Date.now() });
      void writeSyncMeta(SYNC_KEYS.clockSkewMs, skew);
      return skew;
    } catch {
      // Sin red: se conserva el ultimo desfase conocido.
      return get().skewMs;
    }
  },
}));

/** Restaura el desfase guardado en IndexedDB (arranque en frio sin red). */
export async function restoreClockSkew(): Promise<void> {
  const stored = await readSyncMeta<number>(SYNC_KEYS.clockSkewMs);
  if (typeof stored === 'number') {
    useClockSkew.setState({ skewMs: stored });
  }
}
