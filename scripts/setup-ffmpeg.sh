#!/bin/sh
set -eu
case "$(uname -s)-$(uname -m)" in
 Linux-x86_64) ;;
 *) echo "Instale FFmpeg e FFprobe compatíveis com seu sistema no PATH."; exit 1 ;;
esac
mkdir -p .tools/ffmpeg
archive=.tools/ffmpeg/download.tar.xz
curl -fsSL --retry 2 'https://github.com/yt-dlp/FFmpeg-Builds/releases/download/autobuild-2026-11-29-21-54/ffmpeg-N-129398-gbfce5ca571-linux64-gpl.tar.xz' -o "$archive"
python3 - "$archive" <<'EXTRACT'
import hashlib,pathlib,sys,tarfile
archive=pathlib.Path(sys.argv[1])
expected='8240b858d18ef9a725072d457fe9042e1aa7a9d87256759fb5f845c14b9d5acb'
if hashlib.sha256(archive.read_bytes()).hexdigest()!=expected:
    raise SystemExit('Checksum de FFmpeg inválido; instalação interrompida.')
with tarfile.open(archive) as package:
    for name in ['ffmpeg','ffprobe']:
        member=next(m for m in package.getmembers() if m.isfile() and m.name.endswith('/bin/'+name))
        member.name=name
        package.extract(member,archive.parent,filter='data')
archive.unlink()
EXTRACT
.tools/ffmpeg/ffmpeg -version | head -n 1
.tools/ffmpeg/ffprobe -version | head -n 1
