// Package migrations embarque les scripts SQL dans le binaire de l'API.
package migrations

import "embed"

// Files contient les fichiers *.sql, appliqués dans l'ordre alphabétique.
//
//go:embed *.sql
var Files embed.FS
