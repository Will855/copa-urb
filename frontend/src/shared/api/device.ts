import { uuidv4 } from '@/shared/utils/uuid';

const DEVICE_KEY = 'futsalpro.deviceId';

/**
 * Identificador estable de este dispositivo.
 *
 * La consola de mesa opera sobre dos tablets a la vez: el servidor separa
 * los roles (CLOCK / EVENTS) por este identificador. Debe sobrevivir a un
 * recargue, asi que vive en localStorage y se genera una sola vez.
 */
export function getDeviceId(): string {
  try {
    const existing = localStorage.getItem(DEVICE_KEY);
    if (existing) return existing;
    const id = uuidv4();
    localStorage.setItem(DEVICE_KEY, id);
    return id;
  } catch {
    // Sin localStorage (modo privado estricto): id en memoria.
    return uuidv4();
  }
}
