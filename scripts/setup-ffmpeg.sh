#!/bin/sh
set -eu
case "$(uname -s)-$(uname -m)" in
 Linux-x86_64) ;;
 *) echo "Instale FFmpeg e FFprobe compatíveis com seu sistema no PATH."; exit 1 ;;
esac
mkdir -p .tools/ffmpeg
archive=.tools/ffmpeg/download.tar.xz
curl -fsSL --retry 2 'https://github.com/yt-dlp/FFmpeg-Builds/releases/download/autobuild-2026-10-21-18-38/ffmpeg-N-127911-gadfe258a6a-linux64-gpl.tar.xz' -o "$archive"
python3 - "$archive" <<'EXTRACT'
import hashlib,pathlib,sys,tarfile
archive=pathlib.Path(sys.argv[1])
expected='bf3d9ff8c9ff7300b9c31d44becb6a68c12e62af661cc75e3b12fa01f0a5d0d2'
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
