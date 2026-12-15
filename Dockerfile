# syntax=docker/dockerfile:1

# Stage 1: build the Svelte single-page application, and with EDITION=ee the
# frontend plugin of the ee/ features.
FROM node:26.15.0-alpine AS web
ARG EDITION=
WORKDIR /src/web
RUN mkdir -p ../internal/platform/webui ../ee/web/dist
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build
COPY ee/web/ ../ee/web/
RUN if [ "$EDITION" = ee ]; then cd ../ee/web && npm ci --no-audit --no-fund && npm run build; fi

# Stage 2: build a static Go binary with the SPA embedded.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY ee ./ee
COPY --from=web /src/internal/platform/webui/dist ./internal/platform/webui/dist
COPY --from=web /src/ee/web/dist ./ee/web/dist
ARG VERSION=dev
ARG EDITION=
RUN TAGS=""; [ "$EDITION" = ee ] && TAGS="ee"; \
    CGO_ENABLED=0 go build -tags "$TAGS" -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/waylight ./cmd/server \
    && mkdir -p /out/data

# Stage 3: minimal runtime image without shell, running as non-root.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/waylight /waylight
COPY --from=build --chown=65532:65532 /out/data /data
ENV DATABASE_PATH=/data/waylight.db \
    LISTEN_ADDR=:8090 \
    INSTALL_METHOD=docker
EXPOSE 8090
VOLUME ["/data"]
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/waylight", "healthcheck"]
ENTRYPOINT ["/waylight"]
CMD ["serve"]
