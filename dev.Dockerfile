FROM golang:1.23-bullseye

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

## Build the application
RUN go build -o rancak ./cmd/app

EXPOSE 4801

CMD [ "./rancak" ]