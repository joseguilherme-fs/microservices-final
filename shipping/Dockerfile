FROM golang:1.24.5 AS builder
WORKDIR /usr/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -a -installsuffix cgo -o shipping ./cmd/main.go

FROM scratch
COPY --from=builder /usr/src/app/shipping ./shipping
CMD ["./shipping"]