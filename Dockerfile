FROM golang:1.24-alpine AS build

WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/familyplace ./cmd/familyplace

FROM alpine:3.22

RUN addgroup -S familyplace \
    && adduser -S -G familyplace familyplace

WORKDIR /app
COPY --from=build /out/familyplace /app/familyplace

USER familyplace
EXPOSE 8080

ENTRYPOINT ["/app/familyplace"]
