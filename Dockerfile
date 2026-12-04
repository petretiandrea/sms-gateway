FROM golang:1.27-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o app-runnable ./cmd/*.go

FROM alpine:3.25
RUN addgroup -g 10001 -S app && adduser -u 10001 -S -G app app
WORKDIR /home/app
COPY --from=build --chown=app:app /app/app-runnable ./app
COPY --from=build --chown=app:app /app/migrations ./migrations
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["./app"]
