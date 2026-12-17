#!/bin/sh
set -eu

case "$1" in
  migrate)
    if [ "${HAS_SIGNING_KEY:-}" != "${HAS_PUBLIC_KEYS:-}" ]; then
      echo "Set both IDENTITY_SIGNING_KEY and IDENTITY_PUBLIC_KEYS or leave both blank." >&2
      exit 1
    fi
    if [ -n "${HAS_SIGNING_KEY:-}" ]; then
      exec portal67 migrate
    fi
    # Only the migration job can write both volumes. Keep the pair across restarts.
    umask 077
    if [ ! -s private/identity.env ]; then
      portal67 keygen > private/identity.tmp
      mv private/identity.tmp private/identity.env
    fi
    grep '^IDENTITY_PUBLIC_KEYS=' private/identity.env > public/identity.tmp
    mv public/identity.tmp public/identity.env
    ;;
  gateway)
    if [ -z "${IDENTITY_SIGNING_KEY:-}" ]; then
      IDENTITY_SIGNING_KEY="$(sed -n 's/^IDENTITY_SIGNING_KEY=//p' private/identity.env)"
      export IDENTITY_SIGNING_KEY
    fi
    shift
    ;;
  service)
    if [ -z "${IDENTITY_PUBLIC_KEYS:-}" ]; then
      IDENTITY_PUBLIC_KEYS="$(sed -n 's/^IDENTITY_PUBLIC_KEYS=//p' public/identity.env)"
      export IDENTITY_PUBLIC_KEYS
    fi
    shift
    ;;
esac
exec portal67 "$@"
