#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
docker run --rm -v "$PWD:/app" -w /app ghcr.io/cirruslabs/flutter:stable \
  sh -c "flutter pub get && flutter analyze && flutter test && flutter build apk --release && chown -R $(id -u):$(id -g) /app"

echo ""
echo "APK gerado em: $(pwd)/build/app/outputs/flutter-apk/app-release.apk"
