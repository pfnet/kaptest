package cmd

import (
	"fmt"
	"strings"

	"github.com/pfnet/kaptest/internal/util"
	"github.com/spf13/cobra"
)

var (
	version = "v0.0.0"
	commit  = "HEAD"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Version: %s\n", version)
			fmt.Printf("Commit: %s\n", commit)
			fmt.Printf("Default Kubernetes Version: %s\n", util.GetSupportedKubernetesVersion())
			fmt.Printf("Supported Kubernetes Versions: %s\n", strings.Join(supportedVersions(), ", "))
			return nil
		},
	}
}
