//go:build embed_engines

package engine

import "embed"

const binariesDir = "bin/windows_amd64"

//go:embed bin/windows_amd64/*.gz
var binaries embed.FS
