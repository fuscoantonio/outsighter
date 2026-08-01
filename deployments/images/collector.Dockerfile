FROM golang:1.26.5-alpine3.24 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /usr/local/bin/collector ./cmd/collector

FROM alpine:3.24

# tzdata is load-bearing, not hygiene: a source's timestamps are read in its
# own zone, and time.LoadLocation failing falls back to UTC rather than
# erroring - so without the zone database this would silently store Italian
# events two hours off.
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app

COPY --from=build /usr/local/bin/collector /usr/local/bin/collector

USER app
WORKDIR /app
ENTRYPOINT ["collector"]
