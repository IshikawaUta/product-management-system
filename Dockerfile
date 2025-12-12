FROM golang:1.25-alpine AS builder

ENV CGO_ENABLED=0

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -ldflags "-s -w" -o /app/pms_app cmd/server/main.go


FROM alpine:3.18

RUN apk add --no-cache caddy bash 

EXPOSE 80
EXPOSE 443
EXPOSE 7070 

COPY --from=builder /app/pms_app /usr/local/bin/pms_app
COPY web/static /web/static
COPY Caddyfile /etc/caddy/Caddyfile
COPY .env /etc/.env

RUN echo '#!/bin/bash' > /usr/local/bin/entrypoint.sh \
    && echo 'caddy run --config /etc/caddy/Caddyfile &' >> /usr/local/bin/entrypoint.sh \
    && echo '/usr/local/bin/pms_app' >> /usr/local/bin/entrypoint.sh \
    && chmod +x /usr/local/bin/entrypoint.sh

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]