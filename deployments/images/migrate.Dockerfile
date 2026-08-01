FROM golang:1.26.5-alpine3.24 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /usr/local/bin/migrate ./cmd/migrate

FROM alpine:3.24

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 app

COPY --from=build /usr/local/bin/migrate /usr/local/bin/migrate

USER app
WORKDIR /app
ENTRYPOINT ["migrate"]
