//go:build embed_engines

package engine

import "embed"

const binariesDir = "bin/darwin_arm64"

//go:embed bin/darwin_arm64/*.gz
var binaries embed.FS
