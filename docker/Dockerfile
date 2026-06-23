FROM golang:1.25-alpine

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

RUN go mod tidy

CMD ["go", "run", "cmd/main.go"]