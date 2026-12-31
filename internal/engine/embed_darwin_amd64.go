//go:build embed_engines

package engine

import "embed"

const binariesDir = "bin/darwin_amd64"

//go:embed bin/darwin_amd64/*.gz
var binaries embed.FS
