import { useEffect, useMemo, useState } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AlertTriangle, ArrowLeft, Clock, MonitorSmartphone, RefreshCw } from 'lucide-react';
import { getSchedule } from '@/shared/api/public';
import { useMesaStore } from '@/features/mesa/store';
import { useMesaSocket } from '@/features/mesa/useMesaSocket';
import { Scoreboard } from '@/features/mesa/Scoreboard';
import { ClockControls } from '@/features/mesa/ClockControls';
import { EventControls } from '@/features/mesa/EventControls';
import { ActaPanel } from '@/features/mesa/ActaPanel';
import { PresenceBadge, SyncBadge } from '@/features/mesa/StatusBar';
import { Button } from '@/shared/ui/Button';
import { Badge, Card, CardHeader, EmptyState, Spinner } from '@/shared/ui/Primitives';
import { useToasts } from '@/shared/ui/Toast';
import { useSession } from '@/shared/store/session';
import type { Role } from '@/shared/api/types';
import { cn } from '@/shared/utils/cn';

/**
 * Consola de mesa tecnica.
 *
 * Modo cancha: sin menu global, el 100% de la pantalla es marcador fijo
 * + estado de red + controles del operador activo + acta.
 *
 * Funciona sin conexion: cada comando se aplica de forma optimista en el
 * dispositivo y se encola en el Outbox. Al volver la red, el lote sale
 * al servidor con idempotencia por `clientMutationId`.
 */
export function MesaPage() {
  const { slug = '' } = useParams();
  const [params, setParams] = useSearchParams();
  const toast = useToasts((s) => s.push);
  const role = useSession((s) => s.role);

  const schedule = useQuery({
    queryKey: ['schedule', slug],
    queryFn: () => getSchedule(slug),
    enabled: Boolean(slug),
    refetchInterval: 30_000,
  });

  const matchId = params.get('match') ?? schedule.data?.liveMatch?.id ?? undefined;
  const init = useMesaStore((s) => s.init);
  const flush = useMesaStore((s) => s.flush);
  const pending = useMesaStore((s) => s.pending.length);
  const netStatus = useMesaStore((s) => s.netStatus);
  const conflicts = useMesaStore((s) => s.conflicts);
  const lastError = useMesaStore((s) => s.lastError);
  const clearError = useMesaStore((s) => s.clearError);

  useMesaSocket(matchId);

  // Al abrir la consola se carga el estado y se intenta vaciar la cola.
  useEffect(() => {
    if (!matchId || !slug) return;
    void init(matchId, slug);
    void flush();
  }, [matchId, slug, init, flush]);

  // La cola se reintentan sola cuando vuelve la red.
  useEffect(() => {
    const onOnline = () => {
      toast({ tone: 'info', title: 'Conexion recuperada', description: 'Sincronizando la cola local.' });
      void flush();
    };
    window.addEventListener('online', onOnline);
    return () => window.removeEventListener('online', onOnline);
  }, [flush, toast]);

  // Red de seguridad: cada 15 s se reintenta si quedo algo pendiente.
  useEffect(() => {
    if (pending === 0) return;
    const id = window.setInterval(() => {
      if (navigator.onLine) void flush();
    }, 15_000);
    return () => window.clearInterval(id);
  }, [pending, flush]);

  const matches = schedule.data?.matches ?? [];
  const selected = useMemo(
    () => matches.find((m) => m.id === matchId),
    [matches, matchId],
  );

  return (
    <div className="flex min-h-dvh flex-col bg-pitch-950">
      {/* Barra de estado: red, presencia y salida */}
      <header className="flex flex-wrap items-center justify-between gap-2 border-b border-pitch-800 bg-pitch-900 px-3 py-2">
        <div className="flex items-center gap-2">
          <Link
            to={`/${slug}`}
            className="inline-flex items-center gap-1.5 rounded-lg border border-pitch-600 px-2.5 py-1.5 text-xs text-slate-300 hover:text-slate-100"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Salir
          </Link>
          <select
            value={matchId ?? ''}
            onChange={(e) => setParams({ match: e.target.value })}
            className="h-8 max-w-[220px] rounded-lg border border-pitch-600 bg-pitch-950 px-2 text-xs text-slate-200 focus:border-emerald-500 focus:outline-none"
            aria-label="Partido en la mesa"
          >
            {matches.length === 0 ? <option value="">Sin partidos</option> : null}
            {matches.map((m) => (
              <option key={m.id} value={m.id}>
                {m.homeTeam.name} vs {m.awayTeam.name}
              </option>
            ))}
          </select>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <SyncBadge />
          <PresenceBadge />
        </div>
      </header>

      {matchId ? <Scoreboard /> : null}

      <main className="mx-auto w-full max-w-6xl flex-1 px-3 py-4">
        {schedule.isLoading ? (
          <div className="flex justify-center py-10">
            <Spinner />
          </div>
        ) : !matchId ? (
          <EmptyState
            title="No hay partidos en este torneo"
            hint="El administrador debe publicar el fixture antes de abrir la mesa."
            icon={<MonitorSmartphone className="h-6 w-6" />}
          />
        ) : (
          <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,420px)]">
            <div className="space-y-4">
              <OperatorRole />
            </div>

            <Card className="h-fit">
              <CardHeader
                title="Acta en vivo"
                subtitle={selected ? `${selected.homeTeam.name} vs ${selected.awayTeam.name}` : undefined}
                action={
                  pending > 0 ? (
                    <Button size="sm" variant="ghost" onClick={() => void flush()}>
                      <RefreshCw className="h-3.5 w-3.5" /> Sincronizar
                    </Button>
                  ) : null
                }
              />
              <ActaPanel />
            </Card>
          </div>
        )}

        {conflicts.length > 0 ? (
          <Card className="mt-4 border-rose-500/40">
            <CardHeader
              title="Revision manual"
              subtitle="El servidor rechazo estas acciones: no se reintentan solas"
            />
            <ul className="space-y-1.5">
              {conflicts.map((c) => (
                <li key={c.clientMutationId} className="flex items-start gap-2 text-xs">
                  <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-rose-400" />
                  <span className="text-slate-300">
                    <span className="font-semibold text-rose-200">{c.commandType}</span> — {c.message}
                  </span>
                </li>
              ))}
            </ul>
          </Card>
        ) : null}

        {lastError ? (
          <Card className="mt-4 border-rose-500/40">
            <div className="flex items-start justify-between gap-3">
              <p className="text-xs text-rose-200">{lastError}</p>
              <button
                type="button"
                onClick={clearError}
                className="shrink-0 text-[11px] text-slate-400 underline"
              >
                Cerrar
              </button>
            </div>
          </Card>
        ) : null}
      </main>

      <footer className="border-t border-pitch-800 px-3 py-2 text-center text-[11px] text-slate-600">
        Consola de mesa tecnica · dispositivo {useMesaStore.getState().deviceId.slice(0, 8)} ·
        estado {netStatus}
        {role === 'ADMIN' ? ' · sesion admin' : ''}
      </footer>
    </div>
  );
}

/**
 * Selector de rol de operador.
 *
 * La segregacion dual la impone el servidor: un dispositivo que reclama
 * "Reloj" no puede registrar eventos, y viceversa. Si el rol ya esta
 * reclamado por otra tablet, se avisa y se ofrece el modo de respaldo.
 */
function OperatorRole() {
  const operatorRole = useMesaStore((s) => s.operatorRole);
  const roleState = useMesaStore((s) => s.roleState);
  const roleMessage = useMesaStore((s) => s.roleMessage);
  const claim = useMesaStore((s) => s.claim);
  const roleTakenByOther = useMesaStore((s) => s.roleTakenByOther);
  const sessionRole = useSession((s) => s.role);
  const [ackConflict, setAckConflict] = useState(false);

  // El administrador no esta sujeto a la segregacion dual: el servidor le
  // permite operar en ambos roles. Es el modo de un solo dispositivo.
  // (Se usa una funcion para que TypeScript no estreche el tipo del rol.)
  const isAdmin = isAdminRole(sessionRole);

  useEffect(() => {
    if (isAdmin && !operatorRole) void claim('CLOCK');
  }, [isAdmin, operatorRole, claim]);

  if (isAdmin) {
    return (
      <div className="space-y-4">
        <Card>
          <CardHeader
            title="Operador 1 — Reloj"
            subtitle="Sesion de administrador: puede operar en ambos roles"
            action={<Badge tone="purple">Admin</Badge>}
          />
          <ClockControls />
        </Card>
        <Card>
          <CardHeader
            title="Operador 2 — Eventos"
            subtitle="Modo de un solo dispositivo"
            action={<Badge tone="purple">Admin</Badge>}
          />
          <EventControls />
        </Card>
      </div>
    );
  }

  // Mientras se refresca el snapshot (por ejemplo al llegar un evento por el
  // socket) los controles siguen visibles: el operador nunca ve un salto
  // al selector de rol en plena jugada.
  if (operatorRole && roleState !== 'CONFLICT' && roleState !== 'FORBIDDEN') {
    return (
      <Card>
        <CardHeader
          title={operatorRole === 'CLOCK' ? 'Operador 1 — Reloj' : 'Operador 2 — Eventos'}
          subtitle="Este dispositivo opera con este rol. La otra tablet maneja el resto."
          action={<Badge tone="emerald">Activo</Badge>}
        />
        {operatorRole === 'CLOCK' ? <ClockControls /> : <EventControls />}
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader
        title="Elige el rol de este dispositivo"
        subtitle="La mesa separa el reloj y los eventos entre dos operadores"
      />

      {roleMessage ? (
        <p className="mb-3 flex items-start gap-2 rounded-lg border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs text-amber-200">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
          {roleMessage}
        </p>
      ) : null}

      {roleTakenByOther && !ackConflict ? (
        <div className="mb-3 rounded-lg border border-amber-500/40 bg-amber-500/5 p-3">
          {isAdmin ? (
            <>
              <p className="text-xs text-amber-100">
                El rol {roleTakenByOther === 'CLOCK' ? 'Reloj' : 'Eventos'} ya lo tiene otro
                dispositivo. Tu sesion de administrador no esta sujeta a la segregacion dual:
                puedes operar en los dos roles de todas formas.
              </p>
              <Button
                size="sm"
                variant="secondary"
                className="mt-2"
                onClick={() => setAckConflict(true)}
              >
                Entendido
              </Button>
            </>
          ) : (
            <>
              <p className="text-xs text-amber-100">
                El rol ya lo tiene otro dispositivo. Puedes:
              </p>
              <ul className="mt-2 list-disc pl-5 text-[11px] text-slate-300">
                <li>
                  Esperar a que la otra tablet libere el rol, o apagar esa tablet y recargar
                  esta.
                </li>
                <li>
                  Activar el modo de un solo dispositivo: la misma tablet opera el reloj y los
                  eventos.
                  <span className="mt-1 block text-amber-200">
                    Este modo requiere una sesion de administrador: el servidor prohibe que un
                    mismo dispositivo alterne entre los dos roles.
                  </span>
                </li>
              </ul>
              <Button
                size="sm"
                variant="secondary"
                className="mt-3"
                onClick={() => setAckConflict(true)}
              >
                Entendido
              </Button>
            </>
          )}
        </div>
      ) : null}

      <div className="grid gap-3 sm:grid-cols-2">
        <RoleCard
          icon={<Clock className="h-6 w-6" />}
          title="Operador 1"
          subtitle="Reloj, periodos, timeouts y cierre"
          busy={roleState === 'CLAIMING'}
          onClick={() => void claim('CLOCK')}
        />
        <RoleCard
          icon={<MonitorSmartphone className="h-6 w-6" />}
          title="Operador 2"
          subtitle="Goles, faltas, tarjetas y deshacer"
          busy={roleState === 'CLAIMING'}
          onClick={() => void claim('EVENTS')}
        />
      </div>

      <p className="mt-3 text-[11px] text-slate-500">
        El servidor es la autoridad: cada comando lleva un identificador unico generado al tocar
        el boton, de modo que un reintento nunca duplica un gol.
      </p>
    </Card>
  );
}

/** `true` si la sesion es de administrador. */
function isAdminRole(role: Role | null): boolean {
  return role === 'ADMIN';
}

function RoleCard({
  icon,
  title,
  subtitle,
  onClick,
  busy,
}: {
  icon: React.ReactNode;
  title: string;
  subtitle: string;
  onClick: () => void;
  busy?: boolean;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={busy}
      data-testid={`role-${title.includes('1') ? 'clock' : 'events'}`}
      className={cn(
        'flex min-h-[72px] flex-col items-start justify-center gap-1 rounded-2xl border border-pitch-600 bg-pitch-850 p-4 text-left transition-colors',
        'hover:border-emerald-500 hover:bg-pitch-800 disabled:opacity-50',
      )}
    >
      <span className="flex items-center gap-2 text-base font-semibold text-slate-100">
        {icon}
        {title}
      </span>
      <span className="text-xs text-slate-400">{subtitle}</span>
    </button>
  );
}
