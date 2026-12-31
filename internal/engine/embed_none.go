//go:build !embed_engines

package engine

import "embed"

const binariesDir = "bin"

// Binaries for other Kubernetes versions are embedded only with the embed_engines tag,
// since they have to be built by scripts/build-engines.sh beforehand.
var binaries embed.FS
