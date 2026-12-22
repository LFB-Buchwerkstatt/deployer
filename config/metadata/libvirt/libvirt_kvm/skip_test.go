package libvirt_kvm

import (
	"os/exec"
	"testing"
)

func skipWithoutTool(t *testing.T, name string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("%s not found: this test needs a libvirt/KVM host", name)
	}
}
