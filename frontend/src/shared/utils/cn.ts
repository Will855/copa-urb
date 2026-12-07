import { clsx, type ClassValue } from 'clsx';

/** Concatena clases condicionales. */
export function cn(...inputs: ClassValue[]): string {
  return clsx(inputs);
}
