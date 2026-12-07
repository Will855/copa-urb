import { apiFetch } from '@/shared/api/client';
import type { CaptainLoginResponse, TokenResponse } from '@/shared/api/types';

/** Endpoints de autenticacion de staff. */

export const loginStaff = (email: string, password: string) =>
  apiFetch<TokenResponse>('/auth/login', {
    method: 'POST',
    auth: false,
    body: { email, password },
  });

export const refreshAccessToken = (refreshToken: string) =>
  apiFetch<TokenResponse>('/auth/refresh', {
    method: 'POST',
    auth: false,
    body: { refreshToken },
  });

/**
 * Login de capitan.
 *
 * El backend acepta codigo de equipo y PIN, o token de invitacion y PIN.
 * No devuelve refresh token: la sesion de capitan se reestablece con un
 * nuevo login.
 */
export const loginCaptain = (input: {
  accessCode?: string;
  invitationToken?: string;
  pin: string;
}) =>
  apiFetch<CaptainLoginResponse>('/auth/captain/login', {
    method: 'POST',
    auth: false,
    body: {
      accessCode: input.accessCode ?? '',
      invitationToken: input.invitationToken ?? '',
      pin: input.pin,
    },
  });
