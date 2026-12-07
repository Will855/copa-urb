import { Link } from 'react-router-dom';
import { Compass } from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { Button } from '@/shared/ui/Button';
import { Card } from '@/shared/ui/Primitives';

/** 404 de la aplicacion. */
export function NotFoundPage() {
  return (
    <>
      <AppHeader />
      <PageContainer className="max-w-md">
        <Card className="text-center">
          <Compass className="mx-auto mb-3 h-10 w-10 text-slate-500" />
          <h1 className="text-lg font-semibold text-slate-100">Pagina no encontrada</h1>
          <p className="mt-2 text-sm text-slate-400">
            El enlace que seguiste no existe o cambio de direccion.
          </p>
          <div className="mt-5">
            <Link to="/">
              <Button variant="primary">Volver al inicio</Button>
            </Link>
          </div>
        </Card>
      </PageContainer>
    </>
  );
}
