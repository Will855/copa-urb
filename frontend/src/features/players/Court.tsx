import type { ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';
import { COURT_LENGTH, COURT_WIDTH, type LineupSlot } from '@/features/players/formation';

export type CourtOrientation = 'portrait' | 'landscape';

/** Margen alrededor de la cancha, para que entren los arcos. */
const PAD_X = 10;
const PAD_Y = 12;

/**
 * Trazo de la cancha. Apunta al token del tema para que un cambio de paleta
 * llegue tambien al dibujo, no solo a la interfaz.
 */
const LINE = 'var(--color-pitch-300)';
const LINE_STROKE = { stroke: LINE, strokeOpacity: 0.38 } as const;
const LINE_FILL = { fill: LINE, fillOpacity: 0.12 } as const;

/**
 * Cancha de futsal (20 x 40 m) dibujada en SVG.
 *
 * El dibujo siempre se hace en vertical; en horizontal se rota 90 grados
 * en el sentido de las agujas del reloj, de modo que la porteria propia
 * queda a la izquierda y el ataque va hacia la derecha.
 */
export function Court({
  orientation,
  children,
  className,
}: {
  orientation: CourtOrientation;
  children?: ReactNode;
  className?: string;
}) {
  const landscape = orientation === 'landscape';

  return (
    <div
      className={cn(
        'relative w-full overflow-hidden rounded-2xl border border-pitch-700 bg-pitch-950',
        landscape ? 'aspect-[424/220]' : 'aspect-[220/424]',
        className,
      )}
    >
      <svg
        viewBox={landscape ? '-12 -10 424 220' : '-10 -12 220 424'}
        className="absolute inset-0 h-full w-full"
        aria-hidden
      >
        <g transform={landscape ? `translate(${COURT_LENGTH} 0) rotate(90)` : undefined}>
          {/* Franjas de cesped */}
          {Array.from({ length: 8 }, (_, i) => (
            <rect
              key={i}
              x={0}
              y={i * 50}
              width={COURT_WIDTH}
              height={50}
              style={{ fill: i % 2 === 0 ? 'var(--color-pitch-850)' : 'var(--color-pitch-900)' }}
            />
          ))}

          <g fill="none" strokeWidth={1.2} style={LINE_STROKE}>
            {/* Contorno */}
            <rect x={0} y={0} width={COURT_WIDTH} height={COURT_LENGTH} />

            {/* Linea media y circulo central */}
            <line x1={0} y1={200} x2={COURT_WIDTH} y2={200} />
            <circle cx={100} cy={200} r={30} />

            {/* Areas (arcos de 6 m desde cada poste, unidos por la linea de 3,16 m) */}
            <path d="M 25 400 A 60 60 0 0 1 85 340 L 115 340 A 60 60 0 0 1 175 400" />
            <path d="M 25 0 A 60 60 0 0 0 85 60 L 115 60 A 60 60 0 0 0 175 0" />
          </g>

          {/* Puntos de penalti (6 m) y de doble penalti (10 m) */}
          <g style={LINE_FILL}>
            <circle cx={100} cy={200} r={1.6} />
            <circle cx={100} cy={340} r={1.6} />
            <circle cx={100} cy={300} r={1.3} />
            <circle cx={100} cy={60} r={1.6} />
            <circle cx={100} cy={100} r={1.3} />
          </g>

          {/* Porterias */}
          <g strokeWidth={1} style={{ ...LINE_STROKE, ...LINE_FILL }}>
            <rect x={85} y={400} width={30} height={8} />
            <rect x={85} y={-8} width={30} height={8} />
          </g>
        </g>
      </svg>

      {children}
    </div>
  );
}

/**
 * Posicion de un jugador dentro del contenedor de la cancha, en porcentaje.
 *
 * Tiene en cuenta el margen del viewBox y la rotacion del modo horizontal.
 */
export function slotPosition(
  slot: Pick<LineupSlot, 'cx' | 'cy'>,
  orientation: CourtOrientation,
): { left: string; top: string } {
  if (orientation === 'portrait') {
    return {
      left: `${((slot.cx + PAD_X) / (COURT_WIDTH + PAD_X * 2)) * 100}%`,
      top: `${((slot.cy + PAD_Y) / (COURT_LENGTH + PAD_Y * 2)) * 100}%`,
    };
  }
  return {
    left: `${((COURT_LENGTH - slot.cy + PAD_Y) / (COURT_LENGTH + PAD_Y * 2)) * 100}%`,
    top: `${((slot.cx + PAD_X) / (COURT_WIDTH + PAD_X * 2)) * 100}%`,
  };
}
