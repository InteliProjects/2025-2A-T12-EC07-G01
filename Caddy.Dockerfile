FROM caddy:alpine

RUN apk add ca-certificates nss-tools
RUN update-ca-certificates