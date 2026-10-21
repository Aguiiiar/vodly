#!/bin/sh
set -eu
# Development tool only. Pin release and verify the downloaded archive.
version=8.30.1
case "$(uname -s)-$(uname -m)" in
 Linux-x86_64) platform=linux_x64; checksum=551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb ;;
 Darwin-arm64) platform=darwin_arm64; checksum=b40ab0ae55c505963e365f271a8d3846efbc170aa17f2607f13df610a9aeb6a5 ;;
 Darwin-x86_64) platform=darwin_x64; checksum=dfe101a4db2255fc85120ac7f3d25e4342c3c20cf749f2c20a18081af1952709 ;;
 *) echo "Instale Gitleaks 8.30.1 e coloque o binário em .tools/bin/gitleaks."; exit 1 ;;
esac
mkdir -p .tools/bin
archive=".tools/bin/gitleaks-download.tar.gz"
curl -fsSL --retry 2 "https://github.com/gitleaks/gitleaks/releases/download/v${version}/gitleaks_${version}_${platform}.tar.gz" -o "$archive"
python3 - "$archive" "$checksum" <<'CHECK'
import hashlib, pathlib, sys
if hashlib.sha256(pathlib.Path(sys.argv[1]).read_bytes()).hexdigest() != sys.argv[2]:
    raise SystemExit('Checksum de Gitleaks inválido; instalação interrompida.')
CHECK
tar -xzf "$archive" -C .tools/bin gitleaks
rm "$archive"
.tools/bin/gitleaks version
