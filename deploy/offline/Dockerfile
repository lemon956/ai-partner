# Standalone context created by scripts/prepare_offline.py. No registry frontend.
FROM scratch
LABEL org.opencontainers.image.licenses="MIT"
COPY runtime/ /
WORKDIR /app
COPY LICENSE /app/LICENSE
COPY partner /app/partner
COPY frontend/dist frontend/dist
COPY admin/dist admin/dist
COPY --chown=65532:65532 config/ /app/config/
ENV PARTNER_ADDR=0.0.0.0:8000
ENV PARTNER_FRONTEND_DIR=/app/frontend/dist
ENV PARTNER_ADMIN_DIR=/app/admin/dist
ENV PARTNER_CONFIG_FILE=/app/config/partner.yaml
ENV TMPDIR=/tmp
USER 65532:65532
EXPOSE 8000
CMD ["/app/partner"]
