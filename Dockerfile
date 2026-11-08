# Single source of truth for building the `watcloud` binary.
# Both CI (release.yml, ci.yml) and local/cluster development build through this
# Dockerfile so the artifact is identical everywhere.
#
# Build the linux/amd64 binary and extract it to ./dist/watcloud:
#   docker buildx build --platform linux/amd64 --target binary --output type=local,dest=dist .
#
# Pass --platform linux/amd64 on non-amd64 hosts (e.g. Apple Silicon);
# BuildKit defaults TARGETOS/TARGETARCH to the host platform otherwise.

FROM --platform=$BUILDPLATFORM golang:1.24.4 AS build

WORKDIR /src

# Cache module downloads separately from the source build.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Statically linked, stripped binary with trimmed paths for reproducibility.
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/watcloud ./cmd/watcloud

# `--output type=local` copies everything in this scratch stage to the host.
FROM scratch AS binary
COPY --from=build /out/watcloud /watcloud
