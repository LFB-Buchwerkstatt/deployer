# Modernization notes

Goal of the `go-1.27` branch: **compatibility and buildability only**. The design and coding flaws of the 2016 code are kept on purpose; they are teaching material. The untouched original is the tag `original-2016` (commit `506efab`).

- Go version: **1.27.5** (`go 1.27.5` in `go.mod`)
- Docker image: `golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e`
- Module path: `github.com/LFB-Buchwerkstatt/deployer`
- Verify: `docker build --progress=plain .`
- No CI is configured.

## Dependencies

Every module is pinned to exactly the Godeps revision. No upgrades or replacements were needed. (The 2016 tree could not be built from `Godeps/` alone: `infra/utils`, `infra/utils/archutils` and `infra/utils/sysutils` are used but were never vendored. The module contains them at the same revision.)

| Module | Godeps revision | go.mod version |
|---|---|---|
| github.com/clbanning/mxj | 87ef56c6f157 | v0.0.0-20150824181036-87ef56c6f157 |
| github.com/dorzheh/go-dialog | c8e7b7c6fe97 | v0.0.0-20150819201840-c8e7b7c6fe97 |
| github.com/dorzheh/infra | 7a1321c45e85 | v0.0.0-20150325085145-7a1321c45e85 |
| github.com/fatih/structs | a9f7daa9c272 | v0.0.0-20150526064352-a9f7daa9c272 (indirect) |
| golang.org/x/crypto | aedad9a179ec | v0.0.0-20150830180642-aedad9a179ec (indirect) |

**Security warning:** `golang.org/x/crypto` from 2015 has published vulnerabilities in its SSH code, and the 2015 SSH helpers do not verify host keys as a modern client should. Do not use this branch against machines or networks you do not trust.

## Changes

### Build system
| File | Change | Reason |
|---|---|---|
| `go.mod`, `go.sum` | added | Go modules replace GOPATH and Godeps |
| `Godeps/` | removed (still in the tag) | replaced by modules |
| `.travis.yml` | removed (still in the tag) | dead: Go 1.5, godep; no CI wanted |
| `Dockerfile`, `.dockerignore` | added | reproducible build, vet and test |
| `README.md` | section added | the one command to run |

`LICENSE` and all copyright notices are unchanged. `Vagrantfile` is unchanged and therefore still describes the 2016 setup (Go 1.5.3, godep, old import path); it does not work with this branch.

### Source
All `.go` files that imported `github.com/dorzheh/deployer/...` now import `github.com/LFB-Buchwerkstatt/deployer/...`. Other changes:

| File | Change | Reason |
|---|---|---|
| `example/myproduct/env/libvirt/kvm/libvirt.go` | field names added to the `ImageBuilder` and `MetadataBuilder` literals | vet `composites` |
| `example/myproduct/env/openxen/openxen.go` | same | vet `composites` |
| `builder/image/image_test.go` | removed the field `Grub`; `CleanupPre`/`CleanupPost` replaced by one `Cleanup` call, in the order `builder/builders.go` uses (MakeBootable, Cleanup, Convert) | did not compile: those no longer exist |
| `builder/image/image_test.go` | field names added to `sshfs.Config` literal | vet `composites` |
| `builder/image/config_test.go` | `%q` -> `%v` | vet `printf` |
| `config/metadata/libvirt/libvirt_kvm/cpu_tune_config_test.go` | test data is now `[]*guest.NUMA`; `fmt.Printf(x)` -> `fmt.Print(x)` | did not compile; vet `printf` |
| `config/metadata/libvirt/libvirt_kvm/network_config_test.go`, `storage_config_test.go` | third argument `nil` added | did not compile: signature gained a parameter (production code passes `nil`) |
| several `*_test.go` | one `t.Skip` or `skipWithout...` line at the top of the affected tests | see below |
| `skip_test.go` in `builder/image`, `deployer`, `utils/hwinfo/host`, `config/metadata/libvirt/libvirt_kvm`, `drivers/env_driver/libvirt/libvirt_kvm` | added | skip helpers |
| `ui/dialog_ui/dialog_ui.go` | removed two `return nil` after endless loops (`Progress`, `Wait`); in `GetPasswordFromInput` removed the never-run `if confirm` block, the final `return` and the then unused label `MainLoop` | vet `unreachable`; behaviour unchanged |
| `ui/ui.go` | removed a `break` after the endless `InternalLoop` | vet `unreachable`; behaviour unchanged |
| `utils/hwinfo/guest/hwinfo_test.go` | removed a second `return` after the first one | vet `unreachable`; behaviour unchanged |

No other non-test code outside `example/` changed, except import paths.

### Password confirmation in `GetPasswordFromInput`

The 2016 code contains a password confirmation step that **could never run**: `original-2016:ui/dialog_ui/dialog_ui.go`, lines 326-353 (with the trailing `return` on line 355). The password loop above it (lines 308-325) has no `break`; it can only leave the function. So the first non-empty password is returned and the `confirm` argument is ignored. The only caller (`ui/ui.go:202`) passes `false`.

The dead block had further bugs that would have shown if it had run: line 340 calls `err.Error()` without a nil check (panic on success), every branch of that `switch` leaves the loop, and so the comparison `passwd1 == passwd2` on line 350 was unreachable too.

The block was removed only to satisfy `go vet`. The logic was **not** repaired: the confirmation is still never asked for or compared. Read the original with `git show original-2016:ui/dialog_ui/dialog_ui.go`.

Because the import paths changed, import blocks are no longer in `gofmt` order in places (`utils/hwinfo/host/hwinfo.go` is newly listed by `gofmt -l`; the other files it lists were already unformatted in 2016). Nothing was reformatted.

`go 1.27.5` in `go.mod` also switches on per-iteration loop variables (Go 1.22). No code was changed for it.

## go vet

Plain `go vet ./...` passes, and the Dockerfile runs it. The seven `unreachable code` findings of the original were removed as listed above.

## Skipped tests

| Test | Skipped when | In the Docker build |
|---|---|---|
| `builder/image`: TestLocalImage | not root, or `qemu-img`, `losetup`, `/tmp/kpartx` or loop devices missing | skipped |
| `builder/image`: TestRemoteImage | the above, or `sshfs`, `fusermount`, sshd on 127.0.0.1:22 missing | skipped |
| `config/bundle`: TestParseConfig | always: **known original bug** | skipped |
| `config/metadata/libvirt/libvirt_kvm`: TestMultiQueueSupported | no `virsh` | skipped |
| `drivers/env_driver/libvirt/libvirt_kvm`: TestEmulator, TestVersion | no `virsh` | skipped |
| `drivers/env_driver/openxen/xen_xl`: TestVersion | no `xl` | skipped |
| `deployer`: TestCreateDestroyRemoteCommonArtifact | no sshd | skipped |
| `utils/hwinfo/host`: TestCPUInfoLocal, TestNICsInfoLocal | no `lshw` or not root | **run** |
| `utils/hwinfo/host`: TestCPUInfoRemote, TestNICInfoRemote | no sshd, no `lshw`, or not root | skipped |
| `utils/hwinfo/host`: TestRAMSizeRemote | no sshd | skipped |
| `utils/hwinfo/host`: TestNUMANodesLocal, TestNUMANodesRemote | no `/sys/devices/system/node/node0` (Remote also: no sshd) | skipped |

Known original bug in TestParseConfig: commit `c09405b` (2015-02-02) changed the tag of `Config.RAM` in the default bundle from `ram` to `ram_mb` (the file was later moved to `config/bundle/default_bundle.go`); the test XML (and the example comment above the type) still say `<ram>`.

The remote tests expect the credentials written in the test files; with an sshd that does not accept them they fail. The files disagree about the root password (`deployer/artifact_test.go:39` and `utils/hwinfo/host/hwinfo_test.go:17`), so one sshd cannot satisfy all of them in one run.

TestLocalImage and TestRemoteImage would probably fail even on a fully equipped host: they call `MakeBootable`, which runs `chroot ... which grub` (`builder/image/image.go:232`) inside a file system the test has just created and left empty. This follows from reading the code; it was not run on real loop devices.

### Limits of what these tests show
- Several tests only print their result and assert nothing beyond "no error".
- `TestAllCPUsPinned` passes **without any hypervisor**: in `AllCPUsPinned`, `virsh ... | awk` returns awk's exit status, so a missing `virsh` looks like "no virtual machines", and 0 of 0 pinned is `true`.
- `TestNICsInfoLocal` passes in this image partly by luck: without the `pci.ids` database `lshw` gives no product name for the network card, so the code ignores the card. With `pci.ids` installed, on a kernel without NUMA support (for example Docker Desktop on Apple Silicon) it fails: `cat /sys/bus/pci/devices/.../numa_node: No such file or directory`.
- `SetCpuTuneDataTest` is never run: its name does not start with `Test`.

## Flaws deliberately left in place

| Where | Flaw |
|---|---|
| `builder/image/image.go:125` | `"ls" + path`: missing space, so the check always fails and the image is re-created with `dd` |
| `builder/image/image.go:211-222, 263, 560`; `deployer/artifact.go:63` | `rm`/`rm -rf` commands built by joining strings, unquoted |
| `builder/builders.go:123` | template output pasted into `echo "..." > file` (shell injection) |
| `post_processor/openxen/xen_xl/post_processor.go:41`; `drivers/env_driver/*/driver.go` | paths and names concatenated into shell commands |
| `builder/image/image.go:351` | error from `fdisk` ignored |
| `builder/image/image.go:575` | `out, er := ...; err != nil` checks the wrong variable: a failed `losetup` is never reported |
| `builder/image/image.go:321-336` | signal handler cleans up but does not exit, so Ctrl-C is swallowed; loop never ends |
| `builder/builders.go:51` | `Cleanup` error ignored (and `Cleanup` runs twice on success) |
| `builder/image/image.go:532`; `deployer/build.go:52` | fixed one-second sleeps instead of waiting for a condition |
| `deployer/build.go:38` onwards | builds cannot be cancelled: no `context`, no timeout |
| `ui/dialog_ui/dialog_ui.go:87`; `ui/ui.go:50, 70, 196, 211, 271, 301`; `controller/steps_controller.go:41`; `config/metadata/config.go:203, 221` | `os.Exit` deep in UI and library code, skipping deferred cleanup |
| `ui/dialog_ui/dialog_ui.go:302` | `confirm` argument silently ignored: a password is never confirmed (see above) |
| `ui/dialog_ui/dialog_ui.go:168-181` | busy polling loop with `default:` and a sleep instead of a blocking `select` |
| `utils/hwinfo/host/hwinfo.go:44` | cache file written with mode `0` (unreadable for non-root) |
| `utils/hwinfo/host/hwinfo.go:286` | error ignored |
| `utils/runfunc.go:44` | `"sudo " + command` only elevates the first command of a pipeline or list |

## Not verified

Nothing was run against a real hypervisor, loop devices or a real deployment; "builds and tests pass" does not mean the tool deploys anything on a current system. In particular the SSHFS helper in `dorzheh/infra` asks for the `arcfour` cipher, which current OpenSSH no longer offers, so remote image building is expected to fail at run time.

A one-off manual check (not part of the Docker build), with an sshd inside a container: TestCreateDestroyRemoteCommonArtifact and TestCPUInfoRemote passed against OpenSSH 9.2, so the 2015 SSH library can still log in with a password. TestNICInfoRemote failed with the `numa_node` error described above.
