/*
Copyright 2026 Preferred Networks, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package engine runs the kaptest binaries that are built against other Kubernetes versions.
// A Go binary cannot contain multiple versions of k8s.io/apiserver, so each version has its own binary,
// and release builds embed them.
package engine

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"strings"
	"syscall"
)

const (
	prefix = "kaptest-k8s"
	suffix = ".gz"
)

// Versions returns the Kubernetes versions of the embedded binaries in form of "1.xx".
func Versions() []string {
	return versions(binaries, binariesDir)
}

func versions(fsys fs.FS, dir string) []string {
	names, err := fs.Glob(fsys, path.Join(dir, prefix+"*"+suffix))
	if err != nil {
		panic(err)
	}
	res := make([]string, 0, len(names))
	for _, name := range names {
		res = append(res, strings.TrimSuffix(strings.TrimPrefix(path.Base(name), prefix), suffix))
	}
	return res
}

// Run extracts the embedded binary for the Kubernetes version to a temporary file and runs it with args.
// It returns *exec.ExitError when the binary exits with a non-zero code.
func Run(ctx context.Context, version string, args []string) error {
	return run(ctx, binaries, binariesDir, version, args)
}

func run(ctx context.Context, fsys fs.FS, dir, version string, args []string) error {
	// Without this, the temporary file is left behind when kaptest is interrupted during the extraction.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	bin, err := extract(fsys, dir, version)
	if err != nil {
		return err
	}
	// This is for Windows, where a running binary cannot be removed, and for the case that it fails to start.
	defer os.Remove(bin) //nolint:errcheck

	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the binary for Kubernetes %s: %w", version, err)
	}
	// Remove the binary while it is running so that it is not left behind even if kaptest is interrupted.
	os.Remove(bin) //nolint:errcheck,gosec
	return cmd.Wait()
}

func extract(fsys fs.FS, dir, version string) (string, error) {
	compressed, err := fs.ReadFile(fsys, path.Join(dir, prefix+version+suffix))
	if err != nil {
		return "", fmt.Errorf("read the embedded binary for Kubernetes %s: %w", version, err)
	}
	// The .exe extension is required to run it on Windows.
	f, err := os.CreateTemp("", prefix+version+"-*.exe")
	if err != nil {
		return "", fmt.Errorf("create a temporary file for the binary: %w", err)
	}
	if err := errors.Join(decompress(f, compressed), f.Chmod(0o700), f.Close()); err != nil {
		os.Remove(f.Name()) //nolint:errcheck,gosec
		return "", fmt.Errorf("extract the binary: %w", err)
	}
	return f.Name(), nil
}

func decompress(w io.Writer, compressed []byte) error {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r) //nolint:gosec
	return err
}
