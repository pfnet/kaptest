//go:build embed_engines

package engine

import "embed"

const binariesDir = "bin/linux_amd64"

//go:embed bin/linux_amd64/*.gz
var binaries embed.FS
