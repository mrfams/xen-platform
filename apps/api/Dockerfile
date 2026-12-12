FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/flow-api ./cmd/api

FROM alpine:3.20
RUN addgroup -S flow && adduser -S flow -G flow
USER flow
COPY --from=build /out/flow-api /flow-api
EXPOSE 8080
ENTRYPOINT ["/flow-api"]
