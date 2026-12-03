// Package migrations expone los archivos SQL versionados como un FS embebido.
//
// Embed permite compilar el runner de migraciones en un binario unico:
// en produccion no depende de tener el repositorio en disco.
package migrations

import "embed"

// FS contiene todos los archivos .sql versionados de migracion.
//
//go:embed *.sql
var FS embed.FS
