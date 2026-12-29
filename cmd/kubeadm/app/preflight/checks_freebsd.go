//go:build freebsd

/*
Copyright 2026 The Kubernetes Authors.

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

package preflight

import (
	"golang.org/x/sys/unix"

	utilsexec "k8s.io/utils/exec"

	"k8s.io/kubernetes/cmd/kubeadm/app/util/errors"
)

// Check number of memory required by kubeadm
func (mc MemCheck) Check() (warnings, errorList []error) {
	physmem, err := unix.SysctlUint64("hw.physmem")
	if err != nil {
		return nil, []error{errors.Wrap(err, "failed to get system memory")}
	}
	if actual := physmem / 1024 / 1024; actual < mc.Mem {
		errorList = append(errorList, errors.Errorf("the system RAM (%d MB) is less than the minimum %d MB", actual, mc.Mem))
	}
	return warnings, errorList
}

// addExecChecks adds checks that verify if certain binaries are in PATH
// No-op for FreeBSD.
func addExecChecks(checks []Checker, _ utilsexec.Interface, _ string) []Checker {
	return checks
}
