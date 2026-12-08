# Paleta — escalas completas y contraste

Referencia exhaustiva de la paleta de Copa Urb / FutsalPro. Los cuatro colores de marca
salen de la paleta Coolors `05129139979465981`; el resto son derivaciones deliberadas.

## 1. Los cuatro colores de marca

| # | Hex | HSL | Nombre | Rol |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `#36393b` | `hsl(204 4% 22%)` | Gris pizarra | Neutro: bordes y superficies inertes |
| 2 | `#62a87c` | `hsl(142 73% 52%)` | Verde salvia | Color de marca: relleno de la accion principal |
| 3 | `#7ee081` | `hsl(122 61% 69%)` | Verde vivo | Acento: hover, en vivo, exito, foco |
| 4 | `#e5e1ee` | `hsl(258 28% 91%)` | Marfil lavanda | Texto principal sobre fondo oscuro |

El gris pizarra y el marfil lavanda son neutros: en HSL tienen saturacion alta por estar
cerca de los extremos de la luminosidad, pero se perciben como gris. El matiz violeta del
marfil es intentional: hace que el texto se lea calido sobre el verde y no se mezcle con el
fondo.

### Bloque Coolors para el README

```html
<!-- Coolors Palette Widget -->
<script src="https://coolors.co/palette-widget/widget.js"></script>
<script data-id="05129139979465981">new CoolorsPaletteWidget("05129139979465981", ["36393b","62a87c","7ee081","e5e1ee"]); </script>
```

## 2. Escala de superficies — `pitch-*`

De mas oscuro a mas claro. El matiz verde (~153°) se mantiene en toda la parte profunda:
es lo que hace que la app se lea como "cancha de noche" y no como gris generico.

| Token | Hex | HSL | L (WCAG) | Rol |
| :--- | :--- | :--- | ---: | :--- |
| `pitch-950` | `#060b09` | `hsl(156 29% 3%)` | 0.0030 | Fondo de pagina, barras sticky, cabeceras |
| `pitch-900` | `#0b1410` | `hsl(153 29% 6%)` | 0.0061 | Fondo de app / canvas |
| `pitch-850` | `#0f1a15` | `hsl(153 27% 8%)` | 0.0090 | Superficie elevada (sheet, popover) |
| `pitch-800` | `#14231c` | `hsl(152 27% 11%)` | 0.0143 | Tarjetas, chips, filas de tabla |
| `pitch-700` | `#1b2f26` | `hsl(153 27% 15%)` | 0.0241 | Hover de superficie, borde fuerte |
| `pitch-600` | `#36393b` | `hsl(204 4% 22%)` | 0.0403 | **Marca**: borde estandar y separador |

Los seis ultimos tonos son practicamente indistinguibles entre si a simple vista (L entre
0.003 y 0.040): la jerarquia la dan el borde y el texto, no el relleno. `pitch-600` es el
salto visible, y a proposito: es el gris de la paleta Coolors.

Los seis comparten matiz (~153°) y saturacion (~27%): son el mismo verde desaturado a
distintas luminosidades. Ojo con el numero HSL: a esta luminosidad la saturacion HSL es
matematicamente alta aunque el color se perciba como un gris muy oscuro. Para razonar sobre
el matiz, usar el valor de HSL; para razonar sobre intensidad, usar la columna L.

### Derivar un tono nuevo

No se inventan hex. Un tono se obtiene mezclando con `color-mix` en oklab:

```css
/* Un verde de marca mas apagado, para superficies que no compiten */
--color-pitch-450: color-mix(in oklab, var(--color-pitch-500) 70%, var(--color-pitch-800));

/* Un borde que se ve sobre pitch-900 */
border-color: color-mix(in oklab, var(--color-pitch-600) 70%, transparent);
```

Si el tono nuevo se usa en mas de un sitio, se declara en `@theme` con su rol.

## 3. Escala de marca — `pitch-500` … `pitch-300`

| Token | Hex | L (WCAG) | Rol |
| :--- | :--- | ---: | :--- |
| `pitch-500` | `#62a87c` | 0.3207 | Relleno primario, borde de acento |
| `pitch-400` | `#7ee081` | 0.5934 | Acento vivo: hover, "en vivo", exito, foco |
| `pitch-300` | `#a6e5a8` | 0.6698 | Texto de acento sobre fondo oscuro (derivado de `pitch-400`) |

`pitch-300` se obtiene aclarando `pitch-400` hacia `ink-100`; existe porque `pitch-400` como
texto sobre `pitch-900` ya da 11.5:1 y `pitch-500` da 6.6:1, asi que en la practica
`pitch-300` se reserva para texto de acento sobre superficies claras de la marca.

## 4. Escala de texto — `ink-*`

| Token | Hex | HSL | L (WCAG) | Rol |
| :--- | :--- | :--- | ---: | :--- |
| `ink-100` | `#e5e1ee` | `hsl(258 28% 91%)` | 0.7669 | **Marca**. Titulos, texto principal, cifras |
| `ink-200` | `#b3aec0` | `hsl(257 32% 72%)` | 0.4366 | Texto secundario, descripciones |
| `ink-300` | `#857f91` | `hsl(260 19% 53%)` | 0.2221 | Texto terciario, metadatos, placeholders |
| `ink-400` | `#635d70` | `hsl(259 9% 40%)` | 0.1167 | Deshabilitado, decorativo, separadores |

`ink-400` da 2.97:1 sobre `pitch-900` y 3.14:1 sobre `pitch-950`: **no sirve para texto que
porte informacion**. Solo para iconos decorativos, guiones de hueco vacio y elementos
deshabilitados (que ademas se atenuan con `opacity`, exentos por WCAG). El texto atenuado
—metadatos, captions, placeholders— es `ink-300` (4.9:1 / 5.1:1).

Los cuatro derivan de `ink-100` bajando luminosidad y conservando el matiz violeta del
marfil.

## 5. Estados semanticos

Reservados. Nunca se usan como decoracion y nunca sustituyen a la marca.

| Estado | Token | Hex | Sobre `pitch-900` | Uso |
| :--- | :--- | :--- | ---: | :--- |
| Advertencia | `amber-500` | `#f59e0b` | 8.7:1 | Tiempo agotado, aviso previo |
| Error / sancion | `rose-500` | `#f43f5e` | 5.1:1 | Error, expulsion, amonestado |
| Informativo | `sky-500` | `#0ea5e9` | 6.8:1 | Rol arbitro, aviso neutral |
| Admin | `purple-500` | `#a855f7` | 4.7:1 | Rol admin |

Todos pasan 4.5:1 sobre `pitch-900`. Sus variantes de badge siguen el patron
`bg-<color>/15 text-<color>-300 border-<color>/40` que ya usa `Primitives.tsx`.

## 6. Matriz de contraste (WCAG 2.1)

Ratio = (L1 + 0.05) / (L2 + 0.05). `AAA` >= 7, `AA` >= 4.5, `AA grande` >= 3.

### Texto sobre superficies

| | `pitch-950` | `pitch-900` | `pitch-800` | `pitch-700` | `pitch-600` | `pitch-500` | `pitch-400` |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ink-100` | 15.4 AAA | 14.6 AAA | 12.7 AAA | 11.0 AAA | 9.1 AAA | 2.2 ✗ | 1.3 ✗ |
| `ink-200` | 9.2 AAA | 8.7 AAA | 7.6 AAA | 6.6 AA | 5.4 AA | 1.3 ✗ | 1.3 ✗ |
| `ink-300` | 5.1 AA | 4.9 AA | 4.2 AA | 3.7 AA g | 3.0 AA g | ✗ | ✗ |
| `ink-400` | 3.2 AA g | 3.0 AA g | 2.6 ✗ | ✗ | ✗ | ✗ | ✗ |
| `pitch-500` | 7.0 AAA | 6.6 AA | 5.8 AA | 5.0 AA | 4.1 AA g | ✗ | ✗ |
| `pitch-400` | 12.2 AAA | 11.5 AAA | 10.0 AAA | 8.7 AAA | 7.1 AAA | 1.7 ✗ | ✗ |
| `pitch-300` | 13.6 AAA | 12.8 AAA | 11.2 AAA | 9.7 AAA | 8.0 AAA | ✗ | ✗ |

### Texto sobre rellenos de marca

| Relleno | Texto | Ratio |
| :--- | :--- | ---: |
| `pitch-500` | `pitch-950` | 7.0 AAA |
| `pitch-400` | `pitch-950` | 12.2 AAA |
| `pitch-300` | `pitch-950` | 13.6 AAA |
| `ink-100` | `pitch-950` | 15.4 AAA |

### Reglas que salen de la matriz

1. **Nunca texto de marca sobre relleno de marca**: `ink-100` sobre `pitch-500` da 2.2:1.
   Si el relleno es de marca, el texto es `pitch-950`.
2. **`ink-400` es decorativo**: 3.2:1 como maximo, y solo sobre `pitch-950`/`pitch-900`.
   Para texto que debe leerse, `ink-300` como minimo.
3. **`ink-300` solo con `text-xs` o mas**: sobre `pitch-800` baja a 4.2:1. En parrafos
   largos se usa `ink-200`.
4. **El verde de marca como texto es valido** (`pitch-500` 6.6:1 sobre `pitch-900`), pero
   `pitch-500` nunca se usa para texto pequeno sobre `pitch-600` (4.1:1).
5. **Un borde de `pitch-600` sobre `pitch-950` da 1.7:1**: suficiente para separar
   visualmente, insuficiente si el borde es el unico indicador de que un elemento es
   pulsable. Los controles interactivos llevan ademas texto, icono o `focus-visible`.

## 7. Bordes y superficies translucidas

La clase `surface` (en `index.css`) es la superficie de vidrio del sistema:

```css
.surface {
  background-color: color-mix(in oklab, var(--color-pitch-900) 92%, transparent);
  border: 1px solid color-mix(in oklab, var(--color-pitch-600) 55%, transparent);
  backdrop-filter: blur(6px);
}
```

Se usa en tarjetas, cabeceras y modales. Los tintes de badge usan el mismo patron
`color-mix` con opacidad baja sobre la superficie real.

## 8. Foco

```css
:focus-visible {
  outline: 2px solid var(--color-pitch-400);
  outline-offset: 2px;
}
```

`pitch-400` es el color mas luminoso de la paleta y por eso funciona como foco: se
distingue de cualquier superficie y de cualquier relleno. Los inputs pueden usar ademas
`focus:border-pitch-500`, pero el `outline` global no se elimina.
