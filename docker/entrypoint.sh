#!/bin/sh
set -eu

if [ "$(id -u)" -eq 0 ]; then
  mkdir -p /var/lib/divismart
  chown -R divismart:divismart /var/lib/divismart
  exec su-exec divismart "$@"
fi

exec "$@"
