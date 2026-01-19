FROM golang:1.25.5

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o /podbot main.go

CMD ["/podbot"]
