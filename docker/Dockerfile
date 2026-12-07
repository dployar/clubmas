# Stage 1: Go + Node build
FROM golang:1.27-alpine AS build
WORKDIR /app
RUN apk add --no-cache nodejs npm make gcc g++ sqlite-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/bin/app .
RUN npm ci && npm run build

# Stage 2: runtime
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata postgresql-client
WORKDIR /app
COPY --from=build /app/bin/app /app/bin/app
COPY --from=build /app/public/build /app/public/build
COPY .env.example /app/.env.example
EXPOSE 8000
USER nobody
CMD ["/app/bin/app"]
