# Multi-stage build for the 22_build_distribute command.
#
# Build it from the lessons/ directory (the Go module root), so go.mod and
# go.sum are inside the build context:
#
#   cd lessons
#   docker build -f 22_build_distribute/Dockerfile --build-arg VERSION=1.0.0 -t learning-go/build-distribute:1.0.0 .
#   docker run --rm learning-go/build-distribute:1.0.0
#
# Official references:
#   - https://docs.docker.com/build/building/multi-stage/
#   - https://hub.docker.com/_/golang
#   - https://github.com/GoogleContainerTools/distroless

# --- stage 1: build ---------------------------------------------------------
# The official Go image; the tag pins Go 1.27.1 on Debian 13 (trixie).
FROM golang:1.27.1-trixie AS build

WORKDIR /src

# Copy only the module files first: this layer (the downloaded modules) is
# cached and reused until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
# CGO_ENABLED=0 produces a statically linked binary that needs no libc, so
# it runs on the minimal "static" distroless image. -s -w strip debug data.
# The build context has no .git directory, so no VCS revision is stamped
# (the program reports "unknown").
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/app ./22_build_distribute

# --- stage 2: runtime -------------------------------------------------------
# distroless/static has no shell or package manager - only what a static
# binary needs (CA certificates, tzdata, /etc/passwd). The :nonroot tag
# runs as an unprivileged user (uid 65532).
FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
