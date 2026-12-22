deployer
--------

Deployer is a framework allowing to develop deployment tools intended to build Virtual Appliances and deploy them in different virtual datacenters,NFV and cloud environments.

Building and testing
--------------------

This fork builds with Go 1.27.5. One command builds all packages (including the programs under `example/`), runs `go vet` and runs the tests; only Docker is required:

    docker build --progress=plain .

Tests that need a hypervisor, an SSH server or other hardware are skipped with a message. See [MODERNIZATION.md](MODERNIZATION.md). The 2016 code is preserved at the tag `original-2016`.
