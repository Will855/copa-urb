import { lazy, Suspense, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Newspaper } from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { getNews } from '@/shared/api/public';
import { Badge, Card, EmptyState, Skeleton } from '@/shared/ui/Primitives';
import { formatDateTime } from '@/shared/utils/format';

// El renderizador de Markdown pesa: se carga solo cuando hay una noticia
// con cuerpo que mostrar.
const Markdown = lazy(() => import('react-markdown'));

/** Archivo de noticias filtrable por torneo y categoria. */
export function NewsPage() {
  const [tournamentSlug, setTournamentSlug] = useState('');
  const [category, setCategory] = useState('');

  const news = useQuery({
    queryKey: ['news', tournamentSlug, category],
    queryFn: () =>
      getNews({
        tournamentSlug: tournamentSlug || undefined,
        category: category || undefined,
        limit: 50,
      }),
  });

  const items = news.data?.data ?? [];
  const categories = useMemo(
    () => [...new Set(items.map((n) => n.category).filter(Boolean))],
    [items],
  );

  return (
    <>
      <AppHeader />
      <PageContainer>
        <header className="mb-5">
          <h1 className="text-2xl font-semibold tracking-tight text-slate-100">
            Noticias y comunicados
          </h1>
          <p className="mt-1 text-sm text-slate-400">
            Avisos de jornada, sanciones, apertura de inscripciones y champions.
          </p>
        </header>

        <div className="mb-5 flex flex-col gap-2 sm:flex-row">
          <input
            value={tournamentSlug}
            onChange={(e) => setTournamentSlug(e.target.value)}
            placeholder="Slug del torneo (opcional)"
            className="h-10 flex-1 rounded-lg border border-pitch-600 bg-pitch-900 px-3 text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none"
          />
          <select
            value={category}
            onChange={(e) => setCategory(e.target.value)}
            className="h-10 rounded-lg border border-pitch-600 bg-pitch-900 px-3 text-sm text-slate-200 focus:border-emerald-500 focus:outline-none"
          >
            <option value="">Todas las categorias</option>
            {categories.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
        </div>

        {news.isLoading ? (
          <div className="space-y-3">
            <Skeleton className="h-32" />
            <Skeleton className="h-32" />
          </div>
        ) : items.length === 0 ? (
          <EmptyState title="No hay noticias con esos filtros" icon={<Newspaper className="h-6 w-6" />} />
        ) : (
          <div className="space-y-3">
            {items.map((n) => (
              <Card key={n.id}>
                <div className="mb-2 flex flex-wrap items-center gap-2">
                  <Badge tone="neutral">{n.category}</Badge>
                  {n.isPinned ? <Badge tone="amber">Fijada</Badge> : null}
                  {n.publishedAtUtc ? (
                    <span className="text-[11px] text-slate-500">
                      {formatDateTime(n.publishedAtUtc)}
                    </span>
                  ) : null}
                </div>
                <h2 className="text-base font-semibold text-slate-100">{n.title}</h2>
                <p className="mt-1 text-sm text-slate-400">{n.summary}</p>
                {n.bodyMd ? (
                  <div className="mt-3 border-t border-pitch-700 pt-3 text-sm leading-relaxed text-slate-300 [&_a]:text-emerald-400 [&_li]:ml-4 [&_p]:mb-2 [&_ul]:list-disc">
                    <Suspense fallback={<Skeleton className="h-16 w-full" />}>
                      <Markdown>{n.bodyMd}</Markdown>
                    </Suspense>
                  </div>
                ) : null}
              </Card>
            ))}
          </div>
        )}
      </PageContainer>
    </>
  );
}
