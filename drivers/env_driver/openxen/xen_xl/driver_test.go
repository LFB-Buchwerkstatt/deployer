package xen_xl

import (
	"fmt"
	"os/exec"
	"testing"
)

func TestVersion(t *testing.T) {
	if _, err := exec.LookPath("xl"); err != nil {
		t.Skip("xl not found: this test needs a Xen host")
	}
	d := NewDriver(nil)
	v, err := d.Version()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("DEBUG: driver version => %s\n", v)
}
