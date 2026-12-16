ARG CADDY_IMAGE=docker.io/library/caddy:2.11.9-alpine
FROM ${CADDY_IMAGE}

# Configuration changes must produce a new image, so Compose recreates the
# gateway during the same --build update that deploys the application.
COPY Caddyfile bootstrap.caddy /etc/caddy/
