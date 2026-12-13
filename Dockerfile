FROM golang:1.27.5-alpine AS build

WORKDIR /src
ENV GOTOOLCHAIN=local
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /out/divismart ./cmd/divismart

FROM alpine:3.22

RUN apk add --no-cache ca-certificates su-exec \
  && adduser -D -u 1000 divismart \
  && mkdir -p /var/lib/divismart \
  && chown divismart:divismart /var/lib/divismart

COPY docker/entrypoint.sh /usr/local/bin/divismart-entrypoint.sh
COPY --from=build /out/divismart /usr/local/bin/divismart

RUN chmod 755 /usr/local/bin/divismart-entrypoint.sh /usr/local/bin/divismart

EXPOSE 3001

ENTRYPOINT ["divismart-entrypoint.sh"]
CMD ["divismart", "api"]
