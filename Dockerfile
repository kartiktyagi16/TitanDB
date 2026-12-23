FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod .
COPY internal internal
COPY cmd cmd
RUN CGO_ENABLED=0 go build -trimpath -o /out/titan ./cmd/titan && CGO_ENABLED=0 go build -trimpath -o /out/console ./cmd/console

FROM node:24-alpine AS ui
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci --no-audit --no-fund
COPY web .
COPY docs/bench.json ../docs/bench.json
RUN npm run build

FROM alpine:3.22
WORKDIR /app
RUN mkdir /data && chown 10001:10001 /data
COPY --from=build /out/ /app/
COPY --from=ui /src/web/dist/ /app/web/dist/
USER 10001:10001
ENTRYPOINT ["/app/titan"]
