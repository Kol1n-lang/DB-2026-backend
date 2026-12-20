FROM golang:1.26-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOARCH=amd64 GOOS=linux go build -a -tags netgo -ldflags '-w -extldflags "-static"' -o server-app ./cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=build /app/server-app .

COPY --from=build /app/migrations ./migrations

COPY .env .env

EXPOSE 8080

CMD ["./server-app"]