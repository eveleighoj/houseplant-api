#!/usr/bin/env zsh
set -euo pipefail

# ── Homebrew ──────────────────────────────────────────────────────────────────
if ! command -v brew &>/dev/null; then
  echo "Installing Homebrew..."
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
else
  echo "Homebrew already installed — skipping"
fi

# ── goenv ─────────────────────────────────────────────────────────────────────
if ! brew list goenv &>/dev/null; then
  echo "Installing goenv..."
  brew install goenv
else
  echo "goenv already installed — skipping"
fi

# ── ~/.zshrc block ────────────────────────────────────────────────────────────
ZSHRC="$HOME/.zshrc"
BLOCK_START="# BEGIN houseplant-api settings"
BLOCK_END="# END houseplant-api settings"

if grep -q "$BLOCK_START" "$ZSHRC" 2>/dev/null; then
  echo "Updating ~/.zshrc block..."
  sed -i '' "/$BLOCK_START/,/$BLOCK_END/d" "$ZSHRC"
else
  echo "Adding goenv init to ~/.zshrc..."
fi

cat >> "$ZSHRC" <<'EOF'

# BEGIN houseplant-api settings
# Added by scripts/setup.sh — re-run setup to update this block

# goenv manages Go versions per project via .go-version files
export GOENV_ROOT="$HOME/.goenv"
export PATH="$GOENV_ROOT/bin:$PATH"
eval "$(goenv init -)"
# END houseplant-api settings
EOF

# ── Go (via goenv) ────────────────────────────────────────────────────────────
export GOENV_ROOT="$HOME/.goenv"
export PATH="$GOENV_ROOT/bin:$PATH"
eval "$(goenv init -)"

GO_VERSION=$(tr -d '[:space:]' < .go-version)

if goenv versions | grep -q "$GO_VERSION"; then
  echo "Go $GO_VERSION already installed — skipping"
else
  echo "Installing Go $GO_VERSION..."
  goenv install "$GO_VERSION"
fi

# ── air (live reload) ─────────────────────────────────────────────────────────
if ! command -v air &>/dev/null; then
  echo "Installing air..."
  go install github.com/air-verse/air@latest
else
  echo "air already installed — skipping"
fi

echo ""
echo "Setup complete. Restart your terminal or run: source ~/.zshrc"
