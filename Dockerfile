# Build, vet and test deployer. A failure in any step fails the image build:
#   docker build --progress=plain .
FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e

# Non-hypervisor tools used by the code and its tests.
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      dialog e2fsprogs fdisk kpartx lshw qemu-utils squashfs-tools \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
# "./..." includes the programs under example/.
RUN go build ./...
# The unreachable-code analyzer is off on purpose: the dead code it reports is
# original and documented in MODERNIZATION.md. All other analyzers run.
RUN go vet -unreachable=false ./...
RUN go test -count=1 -v ./...
