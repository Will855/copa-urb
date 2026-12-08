---
name: guia-visual
description: Guia visual y paleta de marca de Copa Urb / FutsalPro. Definicion de tokens de color (familias pitch-* e ink-*), escala dark pitch, roles semanticos, contraste accesible, tipografia, radios, tamano tactil y recetas de componentes. Usar al crear o revisar UI en frontend/src (botones, badges, tarjetas, tablas, estados en vivo, formularios, cronometro), al elegir colores, al anadir un componente nuevo, o cuando se pida "paleta", "colores", "tema", "guia visual", "estilos", "branding" o "accesibilidad de contraste".
---

# Guia visual — Copa Urb / FutsalPro

Sistema visual **dark pitch**: fondo casi negro con matiz verde para legibilidad bajo luz
nocturna y en exteriores, verde salvia como color de marca y verde vivo para lo que esta
en directo.

Fuente de verdad: la paleta Coolors `05129139979465981` → `["36393b","62a87c","7ee081","e5e1ee"]`.
Los cuatro hex son **exactamente** cuatro tokens del tema. No se inventan colores nuevos
sin pasarlos por esta guia.

## 1. Los cuatro colores de marca

| Color | Hex | Token | HSL | Rol unico |
| :--- | :--- | :--- | :--- | :--- |
| Gris pizarra | `#36393b` | `pitch-600` | `hsl(204 4% 22%)` | Neutro: bordes, separadores, superficies inertes |
| Verde salvia | `#62a87c` | `pitch-500` | `hsl(142 26% 52%)` | Color de marca: relleno de la accion principal |
| Verde vivo | `#7ee081` | `pitch-400` | `hsl(122 28% 69%)` | Acento: hover, "en vivo", exito, foco |
| Marfil lavanda | `#e5e1ee` | `ink-100` | `hsl(258 3% 91%)` | Texto principal sobre fondo oscuro |

Los dos verdes no son intercambiables: `pitch-500` es **calma** (identidad), `pitch-400` es
**energia** (estado activo). Ponerlos uno al lado del otro esta bien; usarlos para lo
mismo esta mal.

## 2. Familias de tokens

Definidas en `frontend/src/index.css` dentro de `@theme` (Tailwind v4, config CSS-first).
**Solo se usan estos tokens. Jamás hex sueltos ni las clases `slate-*` / `emerald-*` de
Tailwind**, que eran el tema anterior y ya no quedan en el codigo.

`frontend/src/index.css` es el **único** fichero donde vive la paleta: el código usa
tokens, nunca valores literales. Cambiar los colores de la aplicación se hace ahí y en
ningún otro sitio.

**`pitch-*` — superficies y marca** (de mas oscuro a mas claro)

| Token | Hex | Uso |
| :--- | :--- | :--- |
| `pitch-950` | `#060b09` | Fondo de pagina, barras sticky, cabeceras |
| `pitch-900` | `#0b1410` | Fondo de app / canvas |
| `pitch-850` | `#0f1a15` | Superficie elevada (sheet, popover) |
| `pitch-800` | `#14231c` | Tarjetas (`Card`), chips, filas |
| `pitch-700` | `#1b2f26` | Hover de superficie, borde fuerte |
| `pitch-600` | `#36393b` | **Marca**: borde estandar y separador |
| `pitch-500` | `#62a87c` | **Marca**: relleno primario, borde de acento |
| `pitch-400` | `#7ee081` | **Marca**: vivo / exito / foco |
| `pitch-300` | `#a6e5a8` | Texto de acento sobre fondo oscuro |

**`ink-*` — texto** (de mas claro a mas apagado)

| Token | Hex | Uso | Contraste sobre `pitch-900` |
| :--- | :--- | :--- | :--- |
| `ink-100` | `#e5e1ee` | Titulos, texto principal, cifras | 14.6:1 |
| `ink-200` | `#b3aec0` | Texto secundario, descripciones | 8.7:1 |
| `ink-300` | `#857f91` | Texto terciario, metadatos, placeholders | 4.9:1 |
| `ink-400` | `#635d70` | Deshabilitado, decorativo, separadores | 3.0:1 |

**Estados semanticos** (reservados, nunca decoracion): `amber-*` advertencia, `rose-*` error
y sanction, `sky-*` informativo y rol arbitro, `purple-*` rol admin. Se usan solo con un
badge o icono que los explique.

## 3. Reglas

1. **Nada de hex.** Si hace falta un color, sale de una de las dos familias. Un color nuevo
   se anade a `@theme` con su rol, no en un componente.
2. **Contraste minimo**: 4.5:1 para texto normal, 3:1 para texto grande (>=18.66px o >=14px
   bold), bordes de componentes interactivos y elementos de interfaz. Nunca texto de estado
   sobre el color de marca: `pitch-500` y `pitch-400` llevan texto `pitch-950`.
3. **Un acento por pantalla.** `pitch-500`/`pitch-400` marcan *una* accion o *un* estado
   activo. Si todo esta en verde, nada esta destacado.
4. **Verde no significa nada por si solo.** Si un badge verde no dice "En vivo" o "Confirmado",
   no aporta. Los badges llevan texto.
5. **Foco visible**: `outline: 2px solid` en `pitch-400` (ya global en `index.css`). No se
   elimina el `outline` sin sustituirlo.
6. **Numeros que no bailan**: todo numero de cronometro, marcador o dorsal usa la utilidad
   `.tabular` (`font-variant-numeric: tabular-nums`). Un digito que cambia de ancho rompe la
   lectura en cancha.
7. **Solo tema oscuro.** `color-scheme: dark` esta activo; no se ofrece tema claro.
8. **Respeta `prefers-reduced-motion`** (ya global): sin transiciones propias.
9. **`ink-400` no es un gris de texto.** Da 3.0:1: sirve para iconos decorativos, guiones de
   hueco vacio y elementos deshabilitados (que la app baja ademas con `opacity`), **nunca para
   texto que porte informacion** — ni metadatos, ni captions, ni placeholders. Para eso,
   `ink-300` (4.9:1 sobre `pitch-900`). Un placeholder es texto: tiene que poder leerse.

## 4. Reglas de forma

**Radios**: `rounded-lg` (8px) controles, `rounded-xl` (12px) bloques, `rounded-2xl` (16px)
tarjetas y modales, `rounded-full` pills y avatares. Un solo radio por nivel, no mezclar
`rounded-lg` con `rounded-2xl` en el mismo control.

**Tipografia**: `text-xs` (12) metadatos, `text-sm` (14) cuerpo por defecto, `text-base` (16)
subtitulos, `text-lg`/`text-xl` titulos de seccion, `text-2xl`+ cifras y marcadores. Los
badges usan `text-[11px]` (unica excepcion a la escala). Los titulos en mayusculas llevan
`uppercase tracking-wide` (`CardHeader`).

**Tactil**: en la consola de mesa el operator va de pie, con guantes y a oscuras. Botones de
accion `size="lg"` (56px) o `size="xl"` (72px). Nunca por debajo de 44px un control que se
pulsa durante el partido. El area pulsable real se amplía con `padding`, no con un wrapper.

**Espaciado**: multiplos de 4px; `gap-2` entre controles relacionados, `gap-3`/`gap-4` entre
bloques. Las tarjetas usan `p-4`, las superficies `p-5`.

**Sombras**: casi ninguna. La profundidad viene del color de superficie y del borde
(`border-pitch-600`), no de `shadow-*`. `shadow-2xl` solo para modales.

## 5. Decision: que uso para este fondo

| Necesito | Token |
| :--- | :--- |
| Fondo de pagina / barra fija | `bg-pitch-950` |
| Fondo de la vista | `bg-pitch-900` |
| Tarjeta, chip, fila | `bg-pitch-800` |
| Hover de tarjeta | `bg-pitch-700` |
| Borde estandar | `border-pitch-600` |
| Borde de acento (seleccion, foco suave) | `border-pitch-500` |
| Relleno de boton principal | `bg-pitch-500` + `text-pitch-950` |
| Hover del principal | `bg-pitch-400` + `text-pitch-950` |
| Elemento en vivo / exito | `text-pitch-400` o `bg-pitch-400/15 text-pitch-300` |
| Texto normal | `text-ink-100` / `text-ink-200` |
| Texto atenuado | `text-ink-300` |
| Superficie de vidrio (overlay, header) | clase `surface` |

## 6. Como se trabaja

**Antes de escribir JSX**: decide el rol (superficie / texto / marca / estado) y busca el
token en la tabla. Si no existe, defineslo en `@theme` y lo documentas aqui.

**Al revisar**: busca hex sueltos, `slate-*`, `emerald-*`, gradientes y `bg-white`/`text-black`.
Cada uno es una violacion. Comprueba ademas que el contraste de los pares nuevo sea >= 4.5:1
(texto) o >= 3:1 (bordes).

**Al anadir un componente**: copia el primitivo de `frontend/src/shared/ui/` en vez de
inventar uno. Los primitivos (`Button`, `Badge`, `Card`, `Modal`, `Toast`) ya tienen el
sistema aplicado.

Detalles adicionales:
- `references/paleta.md` — escalas completas, matriz de contraste, el bloque Coolors para el README.
- `references/componentes.md` — recetas listas para copiar de cada patron de UI.
- `references/tokens.md` — el bloque `@theme` exacto, como se cambia la paleta en tres lineas,
  y la tabla de migracion desde el tema viejo.

## 7. Contexto del producto

Copa Inter-Urbanizaciones de Futbol 5. Tres audiencias con necesidades distintas, y el
sistema tiene que servir a las tres:

- **Espectador** (movil, de pie, poca luz): contraste alto, texto grande, un solo acento.
- **Capitan** (movil, formulario de plantilla): estados de validacion claros, sin color
  como unico indicador.
- **Mesa tecnica** (tablet, a oscuras, de pie, sin cobertura): contraste maximo, botones
  enormes, nada que dependa del color solo, todo el estado visible de un vistazo.

En la mesa, el verde `pitch-400` con el punto pulsante (`LiveDot`) es la senal de "esto esta
en vivo": no hay otro lugar donde se use ese brillo.
