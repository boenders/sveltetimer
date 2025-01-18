FROM golang:alpine as build
WORKDIR /app

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

RUN go build -o /app/svelte-timer .

FROM alpine
COPY --from=build /app/svelte-timer /app/svelte-timer
CMD ["/app/svelte-timer"]
