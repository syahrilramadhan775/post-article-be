ARG GO_VERSION=1.25

# Build Stage
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS builder

WORKDIR /src

ARG TARGETOS
ARG TARGETARCH

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out && \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/article-api ./cmd/api && \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/article-migrate ./cmd/migrate && \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/article-seeder ./cmd/seeder

# Runtime Stage
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /out/article-api /article-api
COPY --from=builder --chown=nonroot:nonroot /out/article-migrate /article-migrate
COPY --from=builder --chown=nonroot:nonroot /out/article-seeder /article-seeder

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/article-api"]