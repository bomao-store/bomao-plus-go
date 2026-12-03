FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/bomaos-admin-api ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata libreoffice
RUN adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=build /out/bomaos-admin-api /app/bomaos-admin-api
RUN mkdir -p /app/upload && chown -R app:app /app
USER app
ENV TZ=Asia/Shanghai
EXPOSE 8081
ENTRYPOINT ["/app/bomaos-admin-api"]
