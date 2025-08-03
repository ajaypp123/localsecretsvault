FROM golang:1.22-buster

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o secret-valt .

EXPOSE 8080
CMD ["./secret-valt"]
