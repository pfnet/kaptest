//go:build !k8s1.36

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
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/admission"
	"k8s.io/apiserver/pkg/authorization/authorizer"
)

type unconditionalAuthorizer = authorizer.UnconditionalAuthorizer

func newVersionedObject(obj runtime.Object) admission.LazyObject {
	return admission.NewLazyObject(obj)
}

func versionedObject(attrs *admission.VersionedAttributes) runtime.Object {
	return attrs.VersionedObject.Object()
}
