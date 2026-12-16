ARG NODE_IMAGE=docker.io/library/node:24-alpine
ARG GO_IMAGE=docker.io/library/golang:1.26-alpine
ARG RUNTIME_IMAGE=scratch

FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS frontend
WORKDIR /build
ARG NPM_REGISTRY=https://registry.npmjs.org
COPY frontend/package*.json frontend/
RUN npm --prefix frontend ci --registry="$NPM_REGISTRY" --replace-registry-host=npmjs \
    --fetch-retries=4 --fetch-retry-mintimeout=10000 --fetch-retry-maxtimeout=60000 \
    --fetch-timeout=300000 --no-audit --no-fund
COPY shared/ shared/
COPY frontend/ frontend/
RUN npm --prefix frontend run build

FROM frontend AS admin
WORKDIR /build
COPY admin/package*.json admin/
RUN npm --prefix admin ci --registry="$NPM_REGISTRY" --replace-registry-host=npmjs \
    --fetch-retries=4 --fetch-timeout=300000 --no-audit --no-fund
COPY admin/ admin/
# The admin and Go backend share one purpose/invocation compatibility matrix.
COPY backend/internal/companion/protocols/purpose_invocations.json backend/internal/companion/protocols/
RUN npm --prefix admin run build

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS backend
ARG TARGETARCH
WORKDIR /build
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH}" go build -buildvcs=false -trimpath -ldflags="-s -w" -o /partner ./cmd/partner
# Keep the runtime independent of another registry and package installation.
# Official Go images include this CA bundle; TLS verification stays enabled.
RUN mkdir -p /runtime/etc/ssl/certs /runtime/tmp \
    && cp /etc/ssl/certs/ca-certificates.crt /runtime/etc/ssl/certs/ca-certificates.crt \
    && printf 'nonroot:x:65532:65532:nonroot:/nonexistent:/sbin/nologin\n' > /runtime/etc/passwd \
    && printf 'nonroot:x:65532:\n' > /runtime/etc/group \
    && printf 'hosts: files dns\n' > /runtime/etc/nsswitch.conf \
    && chmod 1777 /runtime/tmp

COPY config/partner.example.yaml /public-config/

FROM ${RUNTIME_IMAGE}
LABEL org.opencontainers.image.licenses="MIT"
COPY --from=backend /runtime/ /
WORKDIR /app
COPY LICENSE /app/LICENSE
COPY --from=backend /partner /app/partner
COPY --from=frontend /build/frontend/dist frontend/dist
COPY --from=admin /build/admin/dist admin/dist
COPY --from=backend --chown=65532:65532 /public-config/ /app/config/
ENV PARTNER_ADDR=0.0.0.0:8000
ENV PARTNER_FRONTEND_DIR=/app/frontend/dist
ENV PARTNER_ADMIN_DIR=/app/admin/dist
ENV PARTNER_CONFIG_FILE=/app/config/partner.yaml
ENV TMPDIR=/tmp
USER 65532:65532
EXPOSE 8000
CMD ["/app/partner"]
