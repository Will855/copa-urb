import { useMatchClock } from '@/shared/utils/useMatchClock';
import type { ClockState } from '@/shared/utils/clock';
import { cn } from '@/shared/utils/cn';

export interface LiveClockDisplayProps {
  clock: ClockState;
  className?: string;
  /** `md` para el hero del portal, `xl` para el marcador de la mesa. */
  size?: 'sm' | 'md' | 'xl';
  showRunningDot?: boolean;
}

/**
 * Marcador de reloj.
 *
 * Es un componente HOJA a proposito: monta su propio intervalo de 250 ms.
 * Si el intervalo viviera en un padre, toda la consola se re-renderizaria
 * 4 veces por segundo y los botones tactiles se sentirian lentos.
 */
export function LiveClockDisplay({
  clock,
  className,
  size = 'md',
  showRunningDot = false,
}: LiveClockDisplayProps) {
  const { display, elapsedMs } = useMatchClock(clock);

  const sizes = {
    sm: 'text-base',
    md: 'text-2xl',
    xl: 'text-5xl',
  } as const;

  return (
    <span
      className={cn(
        'tabular inline-flex items-center gap-2 font-mono font-semibold text-amber-300',
        sizes[size],
        className,
      )}
      title={`${elapsedMs} ms de juego`}
    >
      {showRunningDot && clock.isRunning ? (
        <span className="h-2 w-2 rounded-full bg-emerald-400" />
      ) : null}
      {display}
    </span>
  );
}
