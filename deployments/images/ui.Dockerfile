FROM node:24.13.1-alpine3.22 AS web

WORKDIR /src/web

COPY web/package.json web/package-lock.json ./
RUN npm ci

COPY web/ ./
RUN npm run build

FROM golang:1.26.5-alpine3.24 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web /src/internal/ui/assets/dist ./internal/ui/assets/dist

RUN CGO_ENABLED=0 go build -trimpath -o /usr/local/bin/ui ./cmd/ui

FROM alpine:3.24

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app

COPY --from=build /usr/local/bin/ui /usr/local/bin/ui

USER app
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["ui"]
