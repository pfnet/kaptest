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

package kaptest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
	"k8s.io/apiserver/pkg/admission/plugin/policy/mutating"
	"k8s.io/apiserver/pkg/admission/plugin/policy/validating"
)

// compilePolicy and compileMutatitionAddmissionPolicy are copies of the unexported compilePolicy functions
// in k8s.io/apiserver. This test fails when the original differs from the one that the copies are based on.
// When it fails, apply the change to the copy, using build tags if only some Kubernetes versions have it,
// and update the file in testdata/upstream.
func TestUpstreamCompilePolicy(t *testing.T) {
	tests := []struct {
		name string
		// fn is any exported function in the package of the original.
		fn     any
		file   string
		golden string
	}{
		{name: "validating", fn: validating.NewValidator, file: "plugin.go", golden: "validating_compile_policy.txt"},
		{name: "mutating", fn: mutating.NewDispatcher, file: "compilation.go", golden: "mutating_compile_policy.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pc := reflect.ValueOf(tt.fn).Pointer()
			fnFile, _ := runtime.FuncForPC(pc).FileLine(pc)
			got := funcSource(t, filepath.Join(filepath.Dir(fnFile), tt.file), "compilePolicy")
			want, err := os.ReadFile(filepath.Join("testdata/upstream", tt.golden))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(want), got+"\n"); diff != "" {
				t.Errorf("upstream compilePolicy has changed (-want +got):\n%s", diff)
			}
		})
	}
}

func funcSource(t *testing.T, path, name string) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == name {
			return string(src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset])
		}
	}
	t.Fatalf("%s not found in %s", name, path)
	return ""
}
