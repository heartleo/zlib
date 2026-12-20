FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src/web
COPY web/package*.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-fund --no-audit
COPY web/ ./
RUN npm run build && test -s /src/internal/server/static/embedded/index.html

FROM --platform=$BUILDPLATFORM golang:1.26.12 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY --from=web /src/internal/server/static/ internal/server/static/
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X github.com/heartleo/zlib/internal/zlib.Version=$VERSION" -o /out/zlib ./cmd/zlib && mkdir -p /out/data /out/downloads /out/tmp

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build --chown=1000:1000 /out/ /
ENV HOME=/data ZLIB_DATA_DIR=/data ZLIB_DOWNLOAD_DIR=/downloads
USER 1000:1000
EXPOSE 18765
ENTRYPOINT ["/zlib"]
CMD ["serve","--addr","0.0.0.0:18765"]
