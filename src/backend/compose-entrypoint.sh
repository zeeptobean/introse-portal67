#!/bin/sh
set -eu

# The migration job creates the access token key pair (ADR-003) unless both
# keys are configured. Only identity reads the signing key; every other
# service, including the gateway, reads the public keys.
case "$1" in
  migrate)
    if [ "${HAS_SIGNING_KEY:-}" != "${HAS_PUBLIC_KEYS:-}" ]; then
      echo "Set both JWT_SIGNING_KEY and JWT_PUBLIC_KEYS or leave both blank." >&2
      exit 1
    fi
    if [ -n "${HAS_SIGNING_KEY:-}" ]; then
      exec portal67 migrate
    fi
    # Only the migration job can write both volumes. Keep the pair across restarts.
    umask 077
    if [ ! -s private/jwt.env ]; then
      portal67 keygen > private/jwt.tmp
      mv private/jwt.tmp private/jwt.env
    fi
    grep '^JWT_PUBLIC_KEYS=' private/jwt.env > public/jwt.tmp
    mv public/jwt.tmp public/jwt.env
    ;;
  identity)
    if [ -z "${JWT_SIGNING_KEY:-}" ]; then
      JWT_SIGNING_KEY="$(sed -n 's/^JWT_SIGNING_KEY=//p' private/jwt.env)"
      export JWT_SIGNING_KEY
    fi
    shift
    ;;
  service)
    if [ -z "${JWT_PUBLIC_KEYS:-}" ]; then
      JWT_PUBLIC_KEYS="$(sed -n 's/^JWT_PUBLIC_KEYS=//p' public/jwt.env)"
      export JWT_PUBLIC_KEYS
    fi
    shift
    ;;
esac
exec portal67 "$@"
