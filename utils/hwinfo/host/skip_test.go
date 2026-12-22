package host

import (
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// skipWithoutSSHD skips tests that log in over SSH to this machine.
func skipWithoutSSHD(t *testing.T) {
	t.Helper()
	c, err := net.DialTimeout("tcp", "127.0.0.1:22", time.Second)
	if err != nil {
		t.Skip("sshd not reachable on 127.0.0.1:22: this test needs an SSH server with the credentials in this file")
	}
	c.Close()
}

// skipWithoutLshw skips tests that run lshw, which needs root for full output.
func skipWithoutLshw(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("lshw"); err != nil {
		t.Skip("lshw not found: install the lshw package to run this test")
	}
	if os.Geteuid() != 0 {
		t.Skip("lshw test needs root")
	}
}

// skipWithoutNUMASysfs skips tests that read NUMA topology from sysfs.
func skipWithoutNUMASysfs(t *testing.T) {
	t.Helper()
	if _, err := os.Stat("/sys/devices/system/node/node0"); err != nil {
		t.Skip("/sys/devices/system/node/node0 not found: this test needs a Linux host that exposes NUMA nodes")
	}
}
