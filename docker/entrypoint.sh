#!/bin/sh
set -eu

if [ "$(id -u)" -eq 0 ]; then
  mkdir -p /var/lib/divismart
  chown -R node:node /var/lib/divismart
  exec runuser -u node -- "$@"
fi

exec "$@"
