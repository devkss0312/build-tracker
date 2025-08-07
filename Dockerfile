FROM golang:1.24.5

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO 끄면 GCC 불필요
ENV CGO_ENABLED=0

RUN go build -o main .

EXPOSE 8080
CMD ["./main"]