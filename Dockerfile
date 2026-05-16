FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY *.go .
RUN go build -o stresstest .

FROM alpine:latest
COPY --from=builder /app/stresstest /stresstest
ENTRYPOINT ["/stresstest"]
