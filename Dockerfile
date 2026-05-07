FROM golang:1.25.5-alpine AS builder
WORKDIR /app

# shouldn't need this, since no 3rd party library used
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o redirector

FROM scratch

COPY --from=builder /app/redirector .

EXPOSE 10000
ENTRYPOINT ["./redirector"]
