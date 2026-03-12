# syntax=docker/dockerfile:1.7
ARG GO_VERSION=1.25.6

FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src

# Cache deps
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source
COPY . .

# Build (static by default; OCR uses CGO when enabled)
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/splitbill ./cmd/splitbill

FROM gcr.io/distroless/static:nonroot AS runtime
WORKDIR /app
COPY --from=build /out/splitbill /app/splitbill
COPY --from=build /src/db /app/db
USER nonroot:nonroot

EXPOSE 8080 9090
ENTRYPOINT ["/app/splitbill"]
CMD ["api"]
