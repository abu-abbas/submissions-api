# syntax=docker/dockerfile:1

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Driver SQLite murni Go, jadi binary bisa statis tanpa CGO.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app . \
    && mkdir -p /out/storage/logs /out/storage/app

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /srv
COPY --from=build --chown=nonroot:nonroot /out/app /srv/app
COPY --from=build --chown=nonroot:nonroot /out/storage /srv/storage
ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/srv \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    DATABASE_URL=sqlite:storage/database.sqlite \
    CACHE_STORE=memory \
    LOG_FORMAT=json \
    GOMEMLIMIT=64MiB
USER nonroot:nonroot
EXPOSE 8000
VOLUME ["/srv/storage"]
ENTRYPOINT ["/srv/app"]
