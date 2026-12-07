import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState, type ReactNode } from 'react';

export function AppProviders({ children }: { children: ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            // La consola de mesa trabaja sin red: una query fallida no debe
            // borrar la cache util ni reintentar en bucle.
            retry: (failureCount, error) => {
              const code = (error as { code?: string })?.code;
              if (code === 'NETWORK_ERROR') return false;
              if (code && code.startsWith('HTTP_4')) return false;
              return failureCount < 2;
            },
            staleTime: 15_000,
            refetchOnWindowFocus: true,
          },
          mutations: { retry: false },
        },
      }),
  );

  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}
