#!/usr/bin/env bash
# Setup + launcher for liveTrans:
#   1. ensures a local LibreTranslate instance (in a venv) is installed & running
#   2. builds the Go program
#   3. runs it
#
# Re-running is cheap: the venv and a running server are reused.
set -euo pipefail

cd "$(dirname "$0")"

CONFIG="config.ini"
VENV="${LIVETRANS_VENV:-$HOME/.venv/libretranslate}"

# --- read settings from config.ini (with defaults) ----------------------------
ini() { # ini <key> <default>
  local v
  v=$(grep -iE "^[[:space:]]*$1[[:space:]]*=" "$CONFIG" 2>/dev/null | head -1 | cut -d= -f2- | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
  echo "${v:-$2}"
}
URL=$(ini url "http://localhost:5000")
SOURCE=$(ini source "en")
TARGET=$(ini target "nb")
# Host/port for starting the server, parsed from URL.
HOSTPORT=${URL#*://}
HOST=${HOSTPORT%%:*}
PORT=${HOSTPORT##*:}; PORT=${PORT%%/*}
[ "$PORT" = "$HOST" ] && PORT=5000
# waitress fails to bind the hostname "localhost" on some setups
# (Errno 99: tries ::1 / an unbindable address). Bind the explicit IPv4
# loopback instead; clients can still reach it via "localhost".
BIND_HOST="$HOST"
[ "$BIND_HOST" = "localhost" ] && BIND_HOST="127.0.0.1"
# LibreTranslate only needs the source + target models; "auto" loads all.
if [ "$SOURCE" = "auto" ]; then LOAD_ONLY=""; else LOAD_ONLY="--load-only $SOURCE,$TARGET"; fi

# --- 1. LibreTranslate --------------------------------------------------------
if curl -fsS -m 3 "$URL/languages" >/dev/null 2>&1; then
  echo "LibreTranslate already running at $URL"
else
  if [ ! -x "$VENV/bin/libretranslate" ]; then
    echo "Installing LibreTranslate into $VENV (first run, this downloads a lot)..."
    python3 -m venv "$VENV"
    "$VENV/bin/pip" install --upgrade pip
    "$VENV/bin/pip" install libretranslate
  fi
  echo "Starting LibreTranslate ($SOURCE -> $TARGET) on $BIND_HOST:$PORT ..."
  # shellcheck disable=SC2086
  "$VENV/bin/libretranslate" --host "$BIND_HOST" --port "$PORT" $LOAD_ONLY \
    >/tmp/libretranslate.log 2>&1 &
  LT_PID=$!
  echo "  pid=$LT_PID, logs: /tmp/libretranslate.log"

  printf "Waiting for LibreTranslate to be ready"
  for _ in $(seq 1 60); do
    if curl -fsS -m 2 "$URL/languages" >/dev/null 2>&1; then echo " ok"; break; fi
    if ! kill -0 "$LT_PID" 2>/dev/null; then
      echo; echo "LibreTranslate exited early. Last log lines:"; tail -20 /tmp/libretranslate.log; exit 1
    fi
    printf "."; sleep 2
  done
  curl -fsS -m 2 "$URL/languages" >/dev/null 2>&1 || { echo " timed out"; tail -20 /tmp/libretranslate.log; exit 1; }
fi

# --- 2. build -----------------------------------------------------------------
echo "Building liveTrans..."
go build -o liveTrans .

# --- 3. run -------------------------------------------------------------------
echo "Starting liveTrans. Type anywhere, press SPACE to hear the translation. Ctrl+C to quit."
exec ./liveTrans
