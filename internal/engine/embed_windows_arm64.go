//go:build embed_engines

package engine

import "embed"

const binariesDir = "bin/windows_arm64"

//go:embed bin/windows_arm64/*.gz
var binaries embed.FS
