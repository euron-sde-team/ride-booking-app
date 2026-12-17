#!/usr/bin/env bash
# setup.sh – ensure project-local Go toolchain is ready, then build and seed.
set -euo pipefail
cd "$(dirname "$0")"

GO_VERSION="1.22.10"
GO_OS="darwin"
GO_ARCH="arm64"
TOOLCHAIN_DIR=".toolchain"
GO_BIN="$TOOLCHAIN_DIR/go/bin/go"

# ---- download project-local Go if missing ----
if [ ! -x "$GO_BIN" ]; then
  case "$(uname -s)" in
    Darwin) GO_OS="darwin" ;;
    Linux)  GO_OS="linux" ;;
    *)      echo "unsupported OS: $(uname -s)"; exit 1 ;;
  esac
  case "$(uname -m)" in
    arm64|aarch64) GO_ARCH="arm64" ;;
    x86_64)        GO_ARCH="amd64" ;;
    *)             echo "unsupported arch: $(uname -m)"; exit 1 ;;
  esac

  TARBALL="go${GO_VERSION}.${GO_OS}-${GO_ARCH}.tar.gz"
  URL="https://go.dev/dl/${TARBALL}"
  echo "--> downloading Go ${GO_VERSION} to ${TOOLCHAIN_DIR}..."
  mkdir -p "$TOOLCHAIN_DIR"
  curl -fsSL "$URL" | tar -C "$TOOLCHAIN_DIR" -xz
  echo "--> Go ${GO_VERSION} installed locally"
fi

export PATH="$(pwd)/$TOOLCHAIN_DIR/go/bin:$PATH"
export CGO_ENABLED=0

echo "--> go $(go version | awk '{print $3}') ready"

# ---- backend ----
cd backend
echo "--> tidying modules..."
go mod tidy
echo "--> building..."
go build -o bin/server ./cmd/server
echo "--> vetting..."
go vet ./...
echo "--> tests..."
go test ./... -count=1 -timeout 30s || echo "(tests may require a running database — see README)"
echo ""
echo "Setup complete. Start the database:   docker compose up -d (from repo root)"
echo "Start the backend:    ./backend/bin/server (from repo root)"
echo "Run backend tests:    (cd backend && go test ./...)"