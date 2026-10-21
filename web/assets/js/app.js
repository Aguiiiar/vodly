// Native media controls need local timing; navigation and forms use HTMX.
(() => {
 const player = document.getElementById('player');
 if (!player) return;
 const start = document.getElementById('start');
 const end = document.getElementById('end');
 const seek = document.getElementById('seek');
 const summary = document.getElementById('selection-summary');
 let previewing = false;
 const time = n => { n = Math.max(0, Math.floor(n)); return [Math.floor(n/3600), Math.floor(n/60)%60, n%60].map(v => String(v).padStart(2,'0')).join(':'); };
 function update() {
  const a=Number(start.value), b=Number(end.value);
  end.setCustomValidity(b <= a ? 'O fim deve ser maior que o início.' : '');
  summary.textContent = time(a) + ' — ' + time(b);
 }
 document.getElementById('mark-start').addEventListener('click', () => {start.value=player.currentTime.toFixed(3);update();});
 document.getElementById('mark-end').addEventListener('click', () => {end.value=player.currentTime.toFixed(3);update();});
 document.getElementById('preview-clip').addEventListener('click', () => {
  if (!document.getElementById('clip-form').reportValidity()) return;
  player.currentTime=Number(start.value); previewing=true; player.play().catch(()=>{previewing=false;});
 });
 player.addEventListener('timeupdate',()=>{seek.value=player.currentTime;if(previewing&&player.currentTime>=Number(end.value)){player.pause();player.currentTime=Number(end.value);previewing=false;}});
 seek.addEventListener('input',()=>{previewing=false;player.currentTime=Number(seek.value);});
 start.addEventListener('input',update);end.addEventListener('input',update);update();
})();
