#!/usr/bin/env python3
"""Block sensitive/local paths even when added with git add --force. No file content is printed."""
import pathlib
import re
import subprocess
import sys

args = ['git', 'ls-files', '-z']
if '--staged' in sys.argv:
    args = ['git', 'diff', '--cached', '--name-only', '--diff-filter=ACMR', '-z']
paths = subprocess.check_output(args).decode().split('\0')
blocked = []
for name in filter(None, paths):
    p = pathlib.PurePosixPath(name)
    lower = name.lower()
    parts = [part.lower() for part in p.parts]
    forbidden_dir = any(part in {'data', '.tools', '.secrets', '.aws', '.ssh', '.venv', 'node_modules', 'bin', 'tmp'} for part in parts[:-1])
    forbidden_name = p.name.lower().startswith(('.env', 'credentials', 'secrets.'))
    forbidden_extension = bool(re.search(r'\.(?:env|pem|key|p12|pfx|db|sqlite3?|mp4|mkv|mov|webm|mp3|wav|log)(?:[.-].*)?$', lower))
    if forbidden_dir or forbidden_name or forbidden_extension:
        blocked.append(name)
if blocked:
    print('Arquivos locais ou sensíveis bloqueados no versionamento:')
    print('\n'.join(blocked))
    raise SystemExit(1)
print('Caminhos versionados verificados.')
