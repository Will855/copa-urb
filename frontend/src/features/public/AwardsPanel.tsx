import type { AwardsResponse } from '@/shared/api/types';
import { Badge, EmptyState, Skeleton } from '@/shared/ui/Primitives';
import { Award, Goal, Handshake, Shield } from 'lucide-react';

const CATEGORIES: {
  key: keyof AwardsResponse;
  title: string;
  hint: string;
  tone: 'amber' | 'sky' | 'purple';
  icon: React.ReactNode;
}[] = [
  {
    key: 'pichichi',
    title: 'Pichichi',
    hint: 'Mas goles del torneo',
    tone: 'amber',
    icon: <Goal className="h-4 w-4" />,
  },
  {
    key: 'vallaMenosVencida',
    title: 'Valla menos vencida',
    hint: 'Portero con menos goles en contra',
    tone: 'sky',
    icon: <Shield className="h-4 w-4" />,
  },
  {
    key: 'mvpTorneo',
    title: 'MVP del torneo',
    hint: 'Mejor jugador de la copa',
    tone: 'purple',
    icon: <Handshake className="h-4 w-4" />,
  },
];

/** Cuadro de honor del torneo. */
export function AwardsPanel({
  awards,
  loading,
}: {
  awards?: AwardsResponse;
  loading?: boolean;
}) {
  if (loading) {
    return (
      <div className="grid gap-3 sm:grid-cols-3">
        <Skeleton className="h-28" />
        <Skeleton className="h-28" />
        <Skeleton className="h-28" />
      </div>
    );
  }

  const total = CATEGORIES.reduce((acc, c) => acc + (awards?.[c.key]?.length ?? 0), 0);

  if (!awards || total === 0) {
    return (
      <EmptyState
        title="Los premios se repartiran al final del torneo"
        hint="Pichichi, valla menos vencida y MVP se anuncian cuando termina la ultima jornada."
        icon={<Award className="h-6 w-6" />}
      />
    );
  }

  return (
    <div className="grid gap-3 sm:grid-cols-3">
      {CATEGORIES.map((cat) => {
        const entries = awards[cat.key] ?? [];
        return (
          <div key={cat.key} className="rounded-xl border border-pitch-700 bg-pitch-900 p-3">
            <div className="mb-2 flex items-center gap-2">
              <span className="text-slate-400">{cat.icon}</span>
              <div>
                <p className="text-sm font-semibold text-slate-100">{cat.title}</p>
                <p className="text-[11px] text-slate-500">{cat.hint}</p>
              </div>
            </div>
            {entries.length === 0 ? (
              <p className="text-xs text-slate-500">Sin premios asignados.</p>
            ) : (
              <ol className="space-y-1.5">
                {entries.slice(0, 5).map((a, i) => (
                  <li key={`${a.playerId}-${i}`} className="flex items-center justify-between gap-2">
                    <span className="min-w-0 truncate text-xs text-slate-200">
                      <span className="tabular mr-1.5 text-slate-500">{a.rank}.</span>
                      {a.playerName}
                    </span>
                    <Badge tone={cat.tone}>{a.value}</Badge>
                  </li>
                ))}
              </ol>
            )}
          </div>
        );
      })}
    </div>
  );
}
