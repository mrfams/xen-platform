# Flow API container. Build from the repo root:
#   docker build -f apps/api/Dockerfile -t flow-api .
FROM golang:1.27-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/flow-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/flow-api /flow-api
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/flow-api"]
