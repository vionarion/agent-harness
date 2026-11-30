# Build stage: compile a static binary. GOTOOLCHAIN=auto lets the base
# image's older Go fetch the exact toolchain pinned in go.mod.
FROM golang:1.25-alpine AS build
ENV GOTOOLCHAIN=auto CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/harness ./cmd/harness

# Final stage: alpine for a shell (the bash tool execs "sh -c ..."), kept
# small, running as a non-root user.
FROM alpine:3.20
RUN addgroup -S harness && adduser -S harness -G harness
WORKDIR /workspace
COPY --from=build /out/harness /usr/local/bin/harness
USER harness
ENTRYPOINT ["harness"]
CMD ["-config", "/workspace/harness.yaml"]
