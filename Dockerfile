FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
COPY public ./public
RUN CGO_ENABLED=0 go build -o /out/kalkulator .

FROM alpine:3.20
RUN adduser -D -u 10001 app && mkdir -p /data && chown app /data
USER app
ENV PORT=8080 DATA_DIR=/data
EXPOSE 8080
COPY --from=build /out/kalkulator /usr/local/bin/kalkulator
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:${PORT}/health || exit 1
CMD ["kalkulator"]
