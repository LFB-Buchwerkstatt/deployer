package image

import (
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// skipWithoutImageTools skips tests that partition, format and mount disk images.
func skipWithoutImageTools(t *testing.T) {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("image test needs root")
	}
	for _, tool := range []string{"qemu-img", "losetup", u.Kpartx} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: image test needs it", tool)
		}
	}
	if _, err := os.Stat("/dev/loop-control"); err != nil {
		t.Skip("/dev/loop-control not found: image test needs loop devices")
	}
}

// skipWithoutRemoteImageTools skips the test that mounts a remote image over SSHFS.
func skipWithoutRemoteImageTools(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"sshfs", "fusermount"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: remote image test needs it", tool)
		}
	}
	c, err := net.DialTimeout("tcp", "127.0.0.1:22", time.Second)
	if err != nil {
		t.Skip("sshd not reachable on 127.0.0.1:22: remote image test needs an SSH server")
	}
	c.Close()
}
