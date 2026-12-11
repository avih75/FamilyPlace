ARG FAMILYPLACE_VERSION=dev
ARG FAMILYPLACE_COMMIT=unknown

FROM golang:1.24-alpine AS build

ARG FAMILYPLACE_VERSION
ARG FAMILYPLACE_COMMIT

WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X main.version=${FAMILYPLACE_VERSION} -X main.commit=${FAMILYPLACE_COMMIT}" \
    -o /out/familyplace ./cmd/familyplace

FROM alpine:3.22

RUN addgroup -S familyplace \
    && adduser -S -G familyplace familyplace

WORKDIR /app
COPY --from=build /out/familyplace /app/familyplace

USER familyplace
EXPOSE 8080

ENTRYPOINT ["/app/familyplace"]
