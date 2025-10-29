FROM golang:alpine AS builder

ARG ARCH
ARG PORT

RUN apk update && apk add --no-cache git ca-certificates tzdata && update-ca-certificates

ENV USER=appuser
ENV UID=10001

# https://stackoverflow.com/a/55757473/12429735
RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "${UID}" \
    "${USER}"
WORKDIR $GOPATH/src/backend
COPY . .

RUN GOOS="linux" GOARCH=${ARCH} go build -ldflags="-w -s -X 'backend/constants.BackendPort=${PORT}'" -o /go/bin/backend /go/src/backend/cmd/main.go

FROM scratch

ARG PORT

COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

COPY --from=builder /go/bin/backend /go/bin/backend

WORKDIR /

USER appuser:appuser

EXPOSE ${PORT}

ENTRYPOINT ["/go/bin/backend"]