FROM golang:1.27.3-alpine AS builder

WORKDIR /
COPY go.mod ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -o /main .

FROM alpine:3.23

RUN apk add curl

COPY --from=builder /main /main

EXPOSE 8080

ENTRYPOINT ["/main"]
