#!/bin/sh
set -e

# Runtime home follows JAMECLAW_HOME, then ~/.jameclaw. The non-root image
# starts as root only long enough to make a bind-mounted data directory
# writable by uid 1000, then re-execs this script as the jameclaw user.
# Images without that user (the goreleaser root image) keep ${HOME}/.jameclaw.
if [ "$(id -u)" = "0" ] && id jameclaw >/dev/null 2>&1 && command -v su-exec >/dev/null 2>&1; then
  if [ -z "${JAMECLAW_HOME}" ]; then
    JAMECLAW_HOME=/home/jameclaw/.jameclaw
  fi
  mkdir -p "${JAMECLAW_HOME}"
  chown -R jameclaw:jameclaw "${JAMECLAW_HOME}"
  export JAMECLAW_HOME
  export HOME=/home/jameclaw
  exec su-exec jameclaw:jameclaw "$0" "$@"
fi

if [ -z "${JAMECLAW_HOME}" ]; then
  JAMECLAW_HOME="${HOME}/.jameclaw"
fi
export JAMECLAW_HOME

# First-run: neither config nor workspace exists.
# If config.json is already mounted but workspace is missing we skip onboard to
# avoid the interactive "Overwrite? (y/n)" prompt hanging in a non-TTY container.
if [ ! -d "${JAMECLAW_HOME}/workspace" ] && [ ! -f "${JAMECLAW_HOME}/config.json" ]; then
  jameclaw onboard
  echo ""
  echo "First-run setup complete."
  echo "Edit ${JAMECLAW_HOME}/config.json (add your API key, etc.) then restart the container."
  exit 0
fi

if [ "$#" -eq 0 ]; then
  set -- gateway
fi

exec jameclaw "$@"
