package libvirt_kvm

import (
	"fmt"
	"testing"

	"github.com/LFB-Buchwerkstatt/deployer/utils/hwinfo/guest"
)

var numas = []*guest.NUMA{
	{CellID: 0, CPUPin: map[int][]int{0: {0, 1, 2, 3}}},
}

func SetCpuTuneDataTest(t *testing.T) {
	fmt.Print(setCpuTuneData(numas))
}
