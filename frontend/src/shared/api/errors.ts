import { ApiError } from '@/shared/api/client';

/**
 * Mensajes amigables para el usuario.
 *
 * Los codigos de error del backend son estables: se usan para decidir QUE
 * mostrar, no el texto crudo (que puede ser tecnico).
 */
const MESSAGES: Record<string, string> = {
  RATE_LIMITED: 'Demasiados intentos. Espera un momento y vuelve a probar.',
  UNAUTHORIZED: 'Tu sesion expiro o las credenciales no son correctas.',
  FORBIDDEN: 'No tienes permiso para esta accion.',
  REGISTRATION_CLOSED: 'El plazo de inscripcion ya cerro.',
  NOT_FOUND: 'No encontramos ese recurso.',
  CONFLICT: 'Ya existe un registro con esos datos.',
  INVALID_STATE: 'La operacion no es valida en el estado actual.',
  VALIDATION_ERROR: 'Revisa los datos del formulario.',
  NETWORK_ERROR: 'Sin conexion con el servidor. Se guardo localmente.',
  INTERNAL_ERROR: 'Error del servidor. Intentalo de nuevo.',
};

/** Texto a mostrar al usuario para cualquier error de la API. */
export function friendlyError(err: unknown, fallback = 'Algo salio mal.'): string {
  if (err instanceof ApiError) {
    if (err.code === 'VALIDATION_ERROR') {
      const field = err.details?.field;
      if (typeof field === 'string' && err.details?.reason) {
        return `${String(err.details.reason)}`;
      }
      return err.message || MESSAGES.VALIDATION_ERROR;
    }
    return MESSAGES[err.code] ?? err.message ?? fallback;
  }
  if (err instanceof Error && err.message) return err.message;
  return fallback;
}
