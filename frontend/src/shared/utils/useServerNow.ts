import { useEffect, useState } from 'react';
import { useClockSkew } from '@/shared/store/clock';

/**
 * Hora del servidor, corregida por el desfase medido.
 *
 * El bloqueo por fecha limite se evalua contra el reloj del servidor, no
 * contra el del dispositivo: una tablet con la hora mal puesta no debe
 * poder abrir (ni cerrar) una inscripcion.
 */
export function useServerNow(refetchMs = 30_000): number {
  const skewMs = useClockSkew((s) => s.skewMs);
  const [now, setNow] = useState(() => Date.now() + skewMs);

  useEffect(() => {
    const id = window.setInterval(() => setNow(Date.now() + skewMs), 1000);
    return () => window.clearInterval(id);
  }, [skewMs]);

  useEffect(() => {
    const id = window.setInterval(() => {
      void useClockSkew.getState().measure();
    }, refetchMs);
    return () => window.clearInterval(id);
  }, [refetchMs]);

  return now;
}
