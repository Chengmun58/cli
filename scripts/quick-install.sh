#!/usr/bin/env bash
# Quick-install lark-cli from npm and set up agent skills.
# Usage: bash scripts/quick-install.sh
set -euo pipefail

echo "==> Installing @larksuite/cli from npm..."
npm install -g @larksuite/cli

echo "==> Installing CLI skills for AI agents..."
npx skills add larksuite/cli -y -g

echo ""
lark-cli --version
echo "Installation complete."
echo ""
echo "Next steps:"
echo "  1. lark-cli config init    # configure app credentials"
echo "  2. lark-cli auth login     # authenticate"
echo "  3. lark-cli auth status    # verify"
