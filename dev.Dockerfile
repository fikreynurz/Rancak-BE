FROM golang:1.23-bullseye

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o rancak .

EXPOSE 4501

CMD [ "./rancak" ]