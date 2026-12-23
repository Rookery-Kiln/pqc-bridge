#!/usr/bin/env bash
set -euo pipefail

action="${1:-encrypt}"
#file="${2:-notes.txt}" 
#if []
file="notes.txt"

case "$action" in
    encrypt)
        echo "encrypting $file..."
        go run ./cmd/pqc-bridge encrypt "$file" keys/bob_public.key
        ;;
    decrypt)
        file="notes.txt.pqc"
        echo "decrypting $file..."
        go run ./cmd/pqc-bridge decrypt "$file" keys/bob_private.key
        ;;
    *)
        echo "Usage: $0 {encrypt|decrypt} " >&2
        exit 1
        ;;
esac