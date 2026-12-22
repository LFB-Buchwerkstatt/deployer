package deployer

import (
	"net"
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
