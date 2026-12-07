import '@testing-library/jest-dom/vitest';

/**
 * jsdom no implementa `crypto.randomUUID` ni `matchMedia`.
 * La consola de mesa depende de ambos.
 */
if (!globalThis.crypto?.randomUUID) {
  const { webcrypto } = await import('node:crypto');
  Object.defineProperty(globalThis, 'crypto', { value: webcrypto, configurable: true });
}

if (!window.matchMedia) {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    }),
  });
}
