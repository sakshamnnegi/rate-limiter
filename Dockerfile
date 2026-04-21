FROM golang:1.22-alpine AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd

FROM alpine:3.20
RUN adduser -D -H -u 10001 app
USER app

COPY --from=build /out/api /api
EXPOSE 8080
ENV PORT=8080
CMD ["/api"]
