import type { ReactNode } from 'react';
import { Link, Navigate, useLocation } from 'react-router-dom';
import { ShieldAlert } from 'lucide-react';
import { useSession } from '@/shared/store/session';
import type { Role } from '@/shared/api/types';
import { Button } from '@/shared/ui/Button';
import { SmartBack } from '@/shared/ui/SmartBack';
import { Card } from '@/shared/ui/Primitives';

/**
 * Guardia de rol.
 *
 * Sin sesion, redirige al login conservando el destino. Con sesion pero
 * sin el rol necesario, muestra un aviso explicito en vez de un 404.
 */
export function RequireRole({ roles, children }: { roles: Role[]; children: ReactNode }) {
  const { role, accessToken } = useSession();
  const location = useLocation();

  if (!accessToken) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }

  if (!role || !roles.includes(role)) {
    return (
      <div className="mx-auto max-w-lg px-4 py-16">
        <Card className="text-center">
          <ShieldAlert className="mx-auto mb-3 h-10 w-10 text-amber-400" />
          <h1 className="text-lg font-semibold text-ink-100">Acceso restringido</h1>
          <p className="mt-2 text-sm text-ink-300">
            Esta zona requiere una sesion de {roles.join(' o ')}. Tu sesion actual no tiene ese
            permiso.
          </p>
          <div className="mt-5 flex justify-center gap-2">
            <Link to="/login">
              <Button variant="primary">Cambiar de sesion</Button>
            </Link>
            <SmartBack to="/" label="Volver al inicio" variant="button" buttonVariant="secondary" />
          </div>
        </Card>
      </div>
    );
  }

  return <>{children}</>;
}
