FROM oven/bun:1.4.0 AS frontend
WORKDIR /app
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile
COPY vite.config.ts tsconfig.json ./
COPY resources resources
COPY public public
RUN bun run build

FROM golang:1.27.5-alpine AS backend
WORKDIR /app
ENV GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/nonify .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend /out/nonify /usr/local/bin/nonify
COPY --from=frontend /app/public /app/public
USER 65534:65534
EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/nonify"]
