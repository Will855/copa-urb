import { describe, expect, it } from 'vitest';
import { deriveElapsedMs, formatElapsed, minuteOf, periodLabel } from '@/shared/utils/clock';

describe('deriveElapsedMs', () => {
  it('devuelve el acumulado cuando el reloj esta parado', () => {
    expect(
      deriveElapsedMs({ isRunning: false, accumulatedMs: 450_000, startedAtUtc: null }, 1_000),
    ).toBe(450_000);
  });

  it('suma el tramo en curso al acumulado', () => {
    const startedAt = new Date(1_700_000_000_000).toISOString();
    const elapsed = deriveElapsedMs(
      { isRunning: true, accumulatedMs: 450_000, startedAtUtc: startedAt },
      1_700_000_005_000,
    );
    expect(elapsed).toBe(455_000);
  });

  it('corrige el desfase del reloj del dispositivo', () => {
    const startedAt = new Date(1_700_000_000_000).toISOString();
    // El dispositivo va 30 s atrasado: el servidor va 30 s por delante.
    const elapsed = deriveElapsedMs(
      {
        isRunning: true,
        accumulatedMs: 0,
        startedAtUtc: startedAt,
        clockSkewMs: 30_000,
      },
      1_700_000_000_000,
    );
    expect(elapsed).toBe(30_000);
  });

  it('nunca devuelve tiempo negativo', () => {
    const startedAt = new Date(1_700_000_060_000).toISOString();
    const elapsed = deriveElapsedMs(
      { isRunning: true, accumulatedMs: 0, startedAtUtc: startedAt },
      1_700_000_000_000,
    );
    expect(elapsed).toBe(0);
  });

  it('es estable: misma entrada, misma salida', () => {
    const clock = {
      isRunning: true,
      accumulatedMs: 120_000,
      startedAtUtc: new Date(1_700_000_000_000).toISOString(),
      clockSkewMs: 1_500,
    };
    const now = 1_700_000_010_000;
    expect(deriveElapsedMs(clock, now)).toBe(deriveElapsedMs(clock, now));
  });
});

describe('formatElapsed', () => {
  it('formatea minutos y segundos con ancho fijo', () => {
    expect(formatElapsed(0)).toBe('00:00');
    expect(formatElapsed(65_000)).toBe('01:05');
    expect(formatElapsed(599_000)).toBe('09:59');
  });

  it('suma horas cuando hace falta', () => {
    expect(formatElapsed(3_725_000)).toBe('1:02:05');
  });
});

describe('minuteOf', () => {
  it('el minuto de partido empieza en 1', () => {
    expect(minuteOf(0)).toBe(1);
    expect(minuteOf(60_000)).toBe(2);
  });
});

describe('periodLabel', () => {
  it('etiqueta los periodos', () => {
    expect(periodLabel(1)).toBe('1° Tiempo');
    expect(periodLabel(2)).toBe('2° Tiempo');
  });
});
