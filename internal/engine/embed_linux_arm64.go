//go:build embed_engines

package engine

import "embed"

const binariesDir = "bin/linux_arm64"

//go:embed bin/linux_arm64/*.gz
var binaries embed.FS
