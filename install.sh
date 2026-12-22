#!/bin/bash
set -euo pipefail

REPO="toms74209200/shampoo"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
SKILLS_DIR="${SKILLS_DIR:-$HOME/.claude/skills}"
SKILLS=(
  shampoo-init
  shampoo-start
)

OS=$(uname -s)
ARCH=$(uname -m)

case "$OS/$ARCH" in
  Linux/x86_64) ARTIFACT="shampoo-linux-x86_64" ;;
  Linux/aarch64 | Linux/arm64) ARTIFACT="shampoo-linux-aarch64" ;;
  Darwin/arm64) ARTIFACT="shampoo-macos-aarch64" ;;
  *)
    echo "Unsupported platform: $OS $ARCH" >&2
    exit 1
    ;;
esac

TAG=$(curl -sf "https://api.github.com/repos/$REPO/releases/latest" \
  | grep -o '"tag_name": "[^"]*"' \
  | cut -d'"' -f4) || TAG=""

if [ -z "$TAG" ]; then
  echo "Failed to fetch latest release tag" >&2
  exit 1
fi

URL="https://github.com/$REPO/releases/download/$TAG/$ARTIFACT"

mkdir -p "$INSTALL_DIR" "$SKILLS_DIR"
BIN_TMP=""
SKILLS_TMP=""
trap 'rm -rf "$BIN_TMP" "$SKILLS_TMP"' EXIT
BIN_TMP=$(mktemp -d "$INSTALL_DIR/.shampoo.XXXXXX")
SKILLS_TMP=$(mktemp -d "$SKILLS_DIR/.shampoo.XXXXXX")

echo "Downloading $ARTIFACT and skills ($TAG)..."
curl -fsSL "$URL" -o "$BIN_TMP/shampoo"
chmod +x "$BIN_TMP/shampoo"
for SKILL in "${SKILLS[@]}"; do
  curl -fsSL "https://raw.githubusercontent.com/$REPO/$TAG/skills/$SKILL/SKILL.md" \
    -o "$SKILLS_TMP/$SKILL.md"
done

for SKILL in "${SKILLS[@]}"; do
  mkdir -p "$SKILLS_DIR/$SKILL"
done
mv -f "$BIN_TMP/shampoo" "$INSTALL_DIR/shampoo"
echo "Installed shampoo $TAG to $INSTALL_DIR/shampoo"
for SKILL in "${SKILLS[@]}"; do
  mv -f "$SKILLS_TMP/$SKILL.md" "$SKILLS_DIR/$SKILL/SKILL.md"
  echo "Installed skill $SKILL ($TAG) to $SKILLS_DIR/$SKILL"
done
