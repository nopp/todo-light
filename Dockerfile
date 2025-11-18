# syntax=docker/dockerfile:1

FROM golang:1.25 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN apt-get update && apt-get install -y build-essential && \
    CGO_ENABLED=1 go build -o todo ./cmd/todo && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

FROM golang:1.25
WORKDIR /app
COPY --from=build /app/todo /usr/local/bin/todo

ENV HOST=0.0.0.0
ENV PORT=8080
EXPOSE 8080

CMD ["todo"]
