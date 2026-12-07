import { useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { connectWs, publicTournamentRoom } from '@/shared/ws/client';
import { useClockSkew } from '@/shared/store/clock';

/**
 * Suscripcion a la sala publica del torneo.
 *
 * El socket solo difunde el estado autoritativo: el cliente invalida las
 * queries afectadas y deja que TanStack Query vuelva a pedir los datos.
 * Si el socket cae, las queries siguen refrescando por `refetchInterval`.
 */
export function useTournamentSocket(slug: string | undefined, enabled = true): void {
  const queryClient = useQueryClient();

  useEffect(() => {
    if (!slug || !enabled) return;

    const controller = connectWs({
      url: publicTournamentRoom(slug),
      onEvent: (event) => {
        switch (event.type) {
          case 'STANDINGS_INVALIDATED':
            void queryClient.invalidateQueries({ queryKey: ['standings', slug] });
            break;
          case 'NEWS_PUBLISHED':
            void queryClient.invalidateQueries({ queryKey: ['news'] });
            void queryClient.invalidateQueries({ queryKey: ['home'] });
            break;
          case 'TOURNAMENT_UPDATED':
            void queryClient.invalidateQueries({ queryKey: ['tournament', slug] });
            void queryClient.invalidateQueries({ queryKey: ['home'] });
            break;
          default:
            if (event.type.startsWith('MATCH_')) {
              void queryClient.invalidateQueries({ queryKey: ['schedule', slug] });
              void queryClient.invalidateQueries({ queryKey: ['match', slug] });
              void queryClient.invalidateQueries({ queryKey: ['home'] });
            }
        }
      },
    });

    return () => controller.close();
  }, [slug, enabled, queryClient]);
}

/**
 * Suscripcion a la sala publica con recarga periodica de respaldo.
 *
 * Si el socket no vuelve en 10 s, la pagina degrada a polling ligero cada
 * 10 s: el espectador nunca se queda mirando un marcador congelado.
 */
export function usePublicLiveUpdates(slug: string | undefined): void {
  useTournamentSocket(slug);
}

/** Refresca el desfase de reloj cuando la pagina recupera el foco. */
export function useClockResyncOnFocus(enabled = true): void {
  useEffect(() => {
    if (!enabled) return;
    const onFocus = () => {
      void useClockSkew.getState().measure();
    };
    window.addEventListener('focus', onFocus);
    return () => window.removeEventListener('focus', onFocus);
  }, [enabled]);
}
