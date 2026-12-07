import { useEffect } from 'react';
import { connectWs, mesaRoom } from '@/shared/ws/client';
import { useMesaStore } from '@/features/mesa/store';
import { useClockSkew } from '@/shared/store/clock';
import { useSession } from '@/shared/store/session';

/**
 * Socket de la sala de mesa tecnica.
 *
 * El socket NO acepta comandos: solo difunde el estado autoritativo. Los
 * comandos viajan por HTTP POST. Asi hay un solo camino de escritura por
 * accion, que es la causa clasica de carreras entre dos tablets.
 */
export function useMesaSocket(matchId: string | undefined, enabled = true): void {
  const accessToken = useSession((s) => s.accessToken);
  const setWsStatus = useMesaStore((s) => s.setWsStatus);
  const ingestWsEvent = useMesaStore((s) => s.ingestWsEvent);
  const measure = useClockSkew((s) => s.measure);

  useEffect(() => {
    if (!matchId || !enabled || !accessToken) return;

    const controller = connectWs({
      url: mesaRoom(matchId, accessToken),
      onStatus: (status) => {
        setWsStatus(status);
        // Al reconectar, el reloj del dispositivo se vuelve a contrastar con
        // el del servidor: una tablet puede haber derivado mientras estuvo
        // sin señal.
        if (status === 'open') void measure();
      },
      onEvent: (event) => {
        ingestWsEvent({
          type: event.type,
          stateVersion: event.stateVersion,
          payload: event.payload,
        });
      },
    });

    return () => controller.close();
  }, [matchId, enabled, accessToken, setWsStatus, ingestWsEvent, measure]);
}
