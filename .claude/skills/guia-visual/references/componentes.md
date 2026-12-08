# Recetas de componentes

Clases listas para copiar. Todas usan los tokens de `pitch-*` e `ink-*`.
Los patrones que ya existen en `frontend/src/shared/ui/` son la referencia: cuando
necesites un componente nuevo, copia el primitivo en vez de inventar el JSX.

## 0. Nota sobre los nombres de los tonos

`Badge` usa hoy el tono `'emerald'`. Con la paleta nueva ese tono se renombra a `'brand'`
para que el nombre no mienta (ya no es `emerald` de Tailwind, es el verde de la marca):

```ts
export type BadgeTone = 'neutral' | 'brand' | 'amber' | 'rose' | 'sky' | 'purple';
```

Migracion: `tone="emerald"` → `tone="brand"`.

---

## 1. Botones — `shared/ui/Button.tsx`

```ts
const VARIANTS: Record<ButtonVariant, string> = {
  primary: 'bg-pitch-500 text-pitch-950 hover:bg-pitch-400 active:brightness-95',
  secondary: 'bg-pitch-800 text-ink-100 hover:bg-pitch-700 border border-pitch-600',
  ghost: 'bg-transparent text-ink-200 hover:bg-pitch-800 hover:text-ink-100',
  danger: 'bg-rose-600 text-white hover:bg-rose-500',
  warning: 'bg-amber-500 text-pitch-950 hover:bg-amber-400',
  success: 'bg-pitch-400 text-pitch-950 hover:brightness-95',
  info: 'bg-sky-600 text-white hover:bg-sky-500',
};
```

| Variante | Cuando | Nota |
| :--- | :--- | :--- |
| `primary` | Una sola accion dominante por pantalla | Relleno `pitch-500` + texto `pitch-950` (7.0:1) |
| `secondary` | Accion secundaria, filtros, acciones de tarjeta | Borde `pitch-600` |
| `ghost` | Accion terciaria, icono con etiqueta | Sin borde |
| `success` | Confirmar un resultado, evento valido | Verde vivo `pitch-400` |
| `danger` | Accion irreversible (finalizar, anular, expulsar) | Nunca junto a `primary` en la misma fila |
| `warning` | Confirmacion que requiere atencion | |
| `info` | Accion neutra con marco de color | |

Tamanos (sin cambios): `sm` 36px · `md` 44px · `lg` 56px · `xl` 72px.
En la consola de mesa, todo lo que se pulsa con el pie o de pie: `lg` o `xl`.

**Regla**: si hay dos botones filled en pantalla, uno es `primary` y el otro `secondary`.
Dos `primary` compiten y el usuario no sabe cual es el principal.

---

## 2. Badges — `shared/ui/Primitives.tsx`

```ts
const TONES: Record<BadgeTone, string> = {
  neutral: 'bg-pitch-700 text-ink-200 border-pitch-600',
  brand: 'bg-pitch-500/15 text-pitch-300 border-pitch-500/40',
  amber: 'bg-amber-500/15 text-amber-300 border-amber-500/40',
  rose: 'bg-rose-500/15 text-rose-300 border-rose-500/40',
  sky: 'bg-sky-500/15 text-sky-300 border-sky-500/40',
  purple: 'bg-purple-500/15 text-purple-300 border-purple-500/40',
};
```

Patron universal de tinte: fondo `<color>/15`, texto `<color>-300`, borde `<color>/40`.
El badge nunca es solo color: lleva texto.

---

## 3. Tarjetas

```tsx
<Card className="transition-colors hover:border-pitch-500">
  <CardHeader title="Cuadro" subtitle="5 partidos" action={<Badge tone="brand">En vivo</Badge>} />
  ...
</Card>
```

`Card` ya aplica `surface rounded-2xl p-4`. Al vuelo de un hover, el borde pasa a
`pitch-500` (acento de marca) sin cambiar el fondo: el movimiento se percibe como
"acento", no como "cambio de estado".

Para una tarjeta que representa el elemento vivo del torneo, el borde se marca de forma
permanente: `border-pitch-500`.

---

## 4. Modales — `shared/ui/Modal.tsx`

Fondo del overlay: `bg-black/70 backdrop-blur-sm`. Superficie: `surface rounded-2xl p-5
shadow-2xl`. La sombra es la unica excepcion a "sin sombras": el modal flota sobre el
contenido.

El boton de cerrar: `rounded-lg p-1 text-ink-300 hover:bg-pitch-700 hover:text-ink-100`.

---

## 5. Inputs y formularios

```tsx
<input
  className="h-10 w-full rounded-lg border border-pitch-600 bg-pitch-900 px-3 text-sm
             text-ink-100 placeholder:text-ink-300
             focus:border-pitch-500 focus:outline-none"
/>
```

| Estado | Borde | Texto |
| :--- | :--- | :--- |
| Reposo | `border-pitch-600` | `text-ink-100` |
| Foco | `focus:border-pitch-500` + `outline` global `pitch-400` | `text-ink-100` |
| Error | `border-rose-500` | `text-rose-300` en el mensaje, debajo del campo |
| Deshabilitado | `border-pitch-700` `opacity-50` | `text-ink-400` |

El mensaje de error va **debajo** del campo, en `text-xs text-rose-300`, y el campo lleva
`aria-invalid`. El error nunca se comunica solo con color.

---

## 6. Tablas

```tsx
<thead className="border-b border-pitch-700 text-left text-[11px] uppercase tracking-wide text-ink-400">
<tbody>
  <tr className="border-b border-pitch-800">
    <td className="px-3 py-2 text-sm text-ink-100">…</td>
```

- Cabecera: `text-[11px] uppercase tracking-wide text-ink-400`.
- Cifras: `.tabular` + `text-ink-100`.
- Fila resaltada: `bg-pitch-700`.
- Fila seleccionada: `bg-pitch-500/15` con `text-ink-100`.

---

## 7. Estado en vivo

```tsx
<span className="relative inline-flex h-2.5 w-2.5">
  <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-pitch-400 opacity-75" />
  <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-pitch-500" />
</span>
```

`LiveDot` es el punto pulsante. Es **el unico** sitio donde se usa `animate-ping`: el
brillo de `pitch-400` no se gasta en nada mas. Siempre acompañado de la palabra "En vivo".

---

## 8. Cifras que no deben bailar

Cronometro, marcador y dorsales: siempre `.tabular`.

```tsx
<span className="tabular font-mono text-4xl font-bold text-ink-100">{minutes}:{seconds}</span>
```

Un digito que cambia de ancho (1 -> 0) desplaza el resto de la linea. En la mesa, con dos
tablets mirando a la vez, eso se lee como un error de marcador.

---

## 9. Estados vacios, de carga y de error

```tsx
// Vacio
<div className="rounded-2xl border border-dashed border-pitch-600 px-6 py-10 text-center">
  <p className="text-sm font-medium text-ink-200">Sin partidos programados</p>
  <p className="mt-1 max-w-sm text-xs text-ink-400">El fixture se publica al cerrar el Insights.</p>
</div>

// Carga
<div className="h-4 w-24 animate-pulse rounded-lg bg-pitch-800" />
```

El borde discontinuo (`border-dashed`) es la senal de "aun no hay nada aqui", distinta del
borde solido de un contenedor con contenido.

---

## 10. Marca y logo

```tsx
<span className="grid h-8 w-8 place-items-center rounded-lg bg-pitch-500/15 text-pitch-400">
  <ShieldCheck className="h-5 w-5" />
</span>
<span className="text-base font-semibold tracking-tight text-ink-100">
  Futsal<span className="text-pitch-400">Pro</span>
</span>
```

La marca aparece con `pitch-500/15` de fondo y `pitch-400` de glifo: el icono se lee como
marca, no como un boton pulsable (no lleva `border` ni `hover`).

---

## 11. Cabecera y barras fijas

```tsx
<header className="sticky top-0 z-40 border-b border-pitch-700 bg-pitch-950/85 backdrop-blur">
```

- Fondo: `pitch-950` al 85% + `backdrop-blur` para que el contenido que pasa por debajo
  siga siendo legible.
- Borde inferior: `pitch-700` (mas fuerte que `pitch-600` porque separa dos planos).

---

## 12. Checklist al anadir un componente

1. ¿Que superficie es? `pitch-950` (pagina) / `900` (vista) / `800` (tarjeta) / `700` (hover).
2. ¿Que borde? `pitch-600` (normal) / `pitch-700` (fuerte) / `pitch-500` (acento).
3. ¿Que texto? `ink-100` (principal) / `ink-200` (secundario) / `ink-300` (atenuado).
4. ¿Hace falta acento? Uno solo por pantalla. Si es exito o vivo: `pitch-400`.
5. ¿Las cifras van con `.tabular`?
6. ¿El contraste de cada par texto/fondo es >= 4.5:1 (o >= 3:1 si es texto grande)?
7. ¿El estado se entiende **sin** color? (texto, icono o forma)
8. ¿El control que se pulsa mide al menos 44px? En mesa, 56px o mas.
9. ¿Se ve el foco? No se anula el `outline` sin sustituirlo.
10. ¿Hay un hex suelto o un `slate-*` / `emerald-*`? Eso es un fallo automatico.
