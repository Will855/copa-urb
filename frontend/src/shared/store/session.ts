import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { Role } from '@/shared/api/types';

/**
 * Sesion activa.
 *
 * La guarda en localStorage porque la consola de mesa puede abrirse en frio
 * sin red: el token de arbitro debe sobrevivir a un recargue de la tablet.
 */
interface SessionState {
  accessToken: string | null;
  refreshToken: string | null;
  role: Role | null;
  userId: string | null;
  fullName: string | null;
  teamId: string | null;
  tournamentId: string | null;
  teamName: string | null;
  /** Instante (epoch ms) en que caduca el access token. */
  expiresAt: number | null;

  setSession: (s: Partial<SessionState>) => void;
  clear: () => void;
}

const EMPTY = {
  accessToken: null,
  refreshToken: null,
  role: null,
  userId: null,
  fullName: null,
  teamId: null,
  tournamentId: null,
  teamName: null,
  expiresAt: null,
} as const;

export const useSession = create<SessionState>()(
  persist(
    (set) => ({
      ...EMPTY,
      setSession: (s) => set(s),
      clear: () => set({ ...EMPTY }),
    }),
    {
      name: 'futsalpro.session',
      partialize: (s) => ({
        accessToken: s.accessToken,
        refreshToken: s.refreshToken,
        role: s.role,
        userId: s.userId,
        fullName: s.fullName,
        teamId: s.teamId,
        tournamentId: s.tournamentId,
        teamName: s.teamName,
        expiresAt: s.expiresAt,
      }),
    },
  ),
);

/** Selectores derivados, para no recrear objetos en cada render. */
export const selectIsAuthenticated = (s: SessionState) => Boolean(s.accessToken);
export const selectHasRole = (...roles: Role[]) => (s: SessionState) =>
  Boolean(s.role && roles.includes(s.role));

/**
 * Renueva el access token antes de que expire.
 *
 * El backend rota el refresh token en cada renovacion, asi que el par nuevo
 * reemplaza al anterior. Si falla, la sesion se cierra.
 */
export async function refreshSession(): Promise<string | null> {
  const { refreshToken, setSession, clear } = useSession.getState();
  if (!refreshToken) return null;

  try {
    const res = await fetch(`${import.meta.env.VITE_API_URL ?? 'http://localhost:8080'}/api/v1/auth/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refreshToken }),
    });
    if (!res.ok) {
      clear();
      return null;
    }
    const body = (await res.json()) as { data: { accessToken: string; refreshToken?: string; expiresIn: number } };
    setSession({
      accessToken: body.data.accessToken,
      refreshToken: body.data.refreshToken ?? refreshToken,
      expiresAt: Date.now() + body.data.expiresIn * 1000,
    });
    return body.data.accessToken;
  } catch {
    return null;
  }
}
