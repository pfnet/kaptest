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

package engine

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"testing"
	"testing/fstest"
)

func testFS(t *testing.T, contents map[string]string) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	for version, content := range contents {
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		fsys["bin/"+prefix+version+suffix] = &fstest.MapFile{Data: buf.Bytes()}
	}
	return fsys
}

const helperEnv = "KAPTEST_TEST_HELPER"

// TestMain exits with the code in the first argument when it is run by TestRun as the embedded binary.
func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) != "" {
		code, err := strconv.Atoi(os.Args[1])
		if err != nil {
			panic(err)
		}
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestVersions(t *testing.T) {
	got := versions(testFS(t, map[string]string{"1.37": "a", "1.36": "b"}), "bin")
	if want := []string{"1.36", "1.37"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRun(t *testing.T) {
	// Use the test binary itself as the embedded binary. See TestMain.
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	fsys := testFS(t, map[string]string{"1.36": string(content), "1.37": "not executable"})
	tmpDir := t.TempDir()
	for _, env := range []string{"TMPDIR", "TMP"} {
		t.Setenv(env, tmpDir)
	}
	t.Setenv(helperEnv, "1")

	if err := run(t.Context(), fsys, "bin", "1.36", []string{"0"}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	var exitErr *exec.ExitError
	if err := run(t.Context(), fsys, "bin", "1.36", []string{"3"}); !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Errorf("got %v, want exit status 3", err)
	}
	if err := run(t.Context(), fsys, "bin", "1.37", nil); err == nil || errors.As(err, &exitErr) {
		t.Errorf("got %v, want a start error", err)
	}
	if err := run(t.Context(), fsys, "bin", "1.35", nil); err == nil {
		t.Error("expected an error for the version that is not embedded")
	}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := run(canceled, fsys, "bin", "1.36", []string{"0"}); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("temporary files are left: %v", entries)
	}
}
