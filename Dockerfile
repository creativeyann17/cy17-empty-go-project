FROM golang:1.24-alpine AS build
WORKDIR /build

RUN apk add --no-cache make bash

COPY go.mod ./
RUN go mod download

COPY . .
RUN make build

FROM alpine
WORKDIR /app

RUN apk add --no-cache ca-certificates dumb-init tzdata curl
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
COPY --from=build --chown=appuser:appgroup /build/bin/app .
USER appuser

ENTRYPOINT ["/usr/bin/dumb-init", "--"]
CMD ["./app"]
