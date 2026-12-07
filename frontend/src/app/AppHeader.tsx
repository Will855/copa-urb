import { Link, useLocation } from 'react-router-dom';
import { KeyRound, LogOut, ShieldCheck } from 'lucide-react';
import { useSession } from '@/shared/store/session';
import { Badge } from '@/shared/ui/Primitives';
import { cn } from '@/shared/utils/cn';

const ROLE_LABEL: Record<string, string> = {
  ADMIN: 'Admin',
  REFEREE: 'Árbitro',
  CAPTAIN: 'Capitán',
};

/**
 * Cabecera global.
 *
 * Solo la ven los visores. El acceso a los roles operativos es un boton
 * discreto: el espectador nunca ve pestañas de Admin o de Mesa.
 */
export function AppHeader({ compact = false }: { compact?: boolean }) {
  const { role, fullName, clear } = useSession();
  const location = useLocation();
  const inMesa = location.pathname.endsWith('/mesa');

  if (inMesa) return null;

  return (
    <header className="sticky top-0 z-40 border-b border-pitch-700 bg-pitch-950/85 backdrop-blur">
      <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3">
        <Link to="/" className="flex items-center gap-2">
          <span className="grid h-8 w-8 place-items-center rounded-lg bg-emerald-500/15 text-emerald-400">
            <ShieldCheck className="h-5 w-5" />
          </span>
          <span className="text-base font-semibold tracking-tight text-slate-100">
            Futsal<span className="text-emerald-400">Pro</span>
          </span>
        </Link>

        <nav className="flex items-center gap-2">
          {role ? (
            <Badge tone={role === 'ADMIN' ? 'purple' : role === 'REFEREE' ? 'sky' : 'emerald'}>
              {ROLE_LABEL[role] ?? role}
              {fullName ? ` · ${fullName}` : ''}
            </Badge>
          ) : null}

          {!compact ? (
            <Link
              to="/login"
              className="inline-flex items-center gap-1.5 rounded-lg border border-pitch-600 px-3 py-1.5 text-xs font-medium text-slate-300 transition-colors hover:border-pitch-500 hover:text-slate-100"
            >
              <KeyRound className="h-3.5 w-3.5" />
              Acceso Roles
            </Link>
          ) : null}

          {role ? (
            <button
              type="button"
              onClick={clear}
              className="rounded-lg p-2 text-slate-400 hover:bg-pitch-800 hover:text-slate-100"
              aria-label="Cerrar sesion"
              title="Cerrar sesion"
            >
              <LogOut className="h-4 w-4" />
            </button>
          ) : null}
        </nav>
      </div>
    </header>
  );
}

/** Contenedor de pagina con ancho comodo. */
export function PageContainer({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <main className={cn('mx-auto w-full max-w-6xl px-4 py-5 pb-16', className)}>{children}</main>
  );
}
