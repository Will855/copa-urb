import { Undo2 } from 'lucide-react';
import { useMesaStore } from '@/features/mesa/store';
import { useActa } from '@/features/mesa/useMesaView';
import { EVENT_LABEL } from '@/features/mesa/acta';
import { Badge } from '@/shared/ui/Primitives';
import { cn } from '@/shared/utils/cn';

const EVENT_STYLE: Record<string, string> = {
  GOAL: 'border-emerald-500/40 bg-emerald-500/10 text-emerald-100',
  FOUL: 'border-amber-500/40 bg-amber-500/10 text-amber-100',
  YELLOW: 'border-amber-400/50 bg-amber-400/10 text-amber-100',
  RED: 'border-rose-500/50 bg-rose-500/10 text-rose-100',
};

/**
 * Acta en vivo.
 *
 * "Deshacer" esta siempre visible: es la red de seguridad del operador.
 * Los eventos anulados no se ocultan, se muestran tachados: el deshacer
 * deja rastro de auditoria.
 */
export function ActaPanel({ disabled }: { disabled?: boolean }) {
  const acta = useActa();
  const undo = useMesaStore((s) => s.undo);
  const players = useMesaStore((s) => s.players);

  const playerName = (id?: string) =>
    id ? players.find((p) => p.playerId === id)?.fullName : undefined;

  if (acta.length === 0) {
    return (
      <p className="px-3 py-6 text-center text-xs text-slate-500">
        Todavia no hay eventos en el acta.
      </p>
    );
  }

  return (
    <ul className="divide-y divide-pitch-800">
      {acta.map((e) => (
        <li
          key={e.id}
          className={cn(
            'flex items-center gap-2 px-3 py-2',
            e.voidedAtUtc && 'opacity-60',
          )}
        >
          <span className="tabular w-9 shrink-0 text-xs font-semibold text-slate-400">
            {e.matchMinute}'
          </span>

          <span
            className={cn(
              'shrink-0 rounded-md border px-1.5 py-0.5 text-[10px] font-semibold uppercase',
              EVENT_STYLE[e.eventType] ?? 'border-pitch-600 bg-pitch-800 text-slate-300',
              e.voidedAtUtc && 'line-through',
            )}
          >
            {EVENT_LABEL[e.eventType] ?? e.eventType}
          </span>

          <span className="min-w-0 flex-1 truncate text-xs text-slate-300">
            {e.teamName}
            {e.playerId ? ` · ${playerName(e.playerId) ?? 'Jugador'}` : ''}
          </span>

          {e.pending ? <Badge tone="sky">Pendiente</Badge> : null}
          {e.voidedAtUtc ? <Badge tone="rose">Anulado</Badge> : null}

          {e.canUndo && !disabled ? (
            <button
              type="button"
              onClick={() => void undo(e)}
              className="shrink-0 rounded-lg p-2 text-slate-400 transition-colors hover:bg-pitch-800 hover:text-amber-300"
              title="Deshacer evento"
              aria-label={`Deshacer ${EVENT_LABEL[e.eventType] ?? e.eventType}`}
            >
              <Undo2 className="h-4 w-4" />
            </button>
          ) : null}
        </li>
      ))}
    </ul>
  );
}
