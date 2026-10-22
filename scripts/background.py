#!/usr/bin/env python3
"""Keep the local application running independently of the launching terminal."""
import os
import pathlib
import signal
import subprocess
import sys
import time

root=pathlib.Path(__file__).resolve().parent.parent
runtime=root/'data'
runtime.mkdir(mode=0o700,exist_ok=True)
pidfile=runtime/'server.pid'
binary=root/'bin/vodly'

def running_pid():
    try:
        pid=int(pidfile.read_text())
        if pid<=1:return None
        # Linux-only runtime: never signal a different process after PID reuse.
        executable=pathlib.Path(f'/proc/{pid}/exe').resolve()
        if str(executable).removesuffix(' (deleted)')!=str(binary):return None
        os.kill(pid,0)
        return pid
    except (OSError,ValueError):
        return None

pid=running_pid()
command=sys.argv[1] if len(sys.argv)>1 else 'start'
if command=='stop':
    if pid:
        os.kill(pid,signal.SIGTERM)
        print('Encerramento solicitado. Downloads em andamento poderão ser retomados depois.')
    else:
        print('Nenhuma instância iniciada por este comando está em execução.')
    raise SystemExit(0)
if command!='start':raise SystemExit('Use start ou stop.')
if pid:
    print('Vodly já está em execução em http://127.0.0.1:8787')
    raise SystemExit(0)
with (runtime/'server.log').open('ab') as log:
    process=subprocess.Popen([str(binary)],cwd=root,stdin=subprocess.DEVNULL,stdout=log,stderr=log,start_new_session=True,close_fds=True)
    pidfile.write_text(str(process.pid))
    time.sleep(.6)
    if process.poll() is not None:
        pidfile.unlink(missing_ok=True)
        raise SystemExit('Não foi possível iniciar. Outra instância pode estar usando a porta ou a pasta de dados. Consulte data/server.log.')
print('Vodly iniciado em http://127.0.0.1:8787. Use make stop para encerrar.')
