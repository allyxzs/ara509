package main

// UI-objeto: álbum de bebê aberto sobre a cômoda, com varal de roupinhas
// pendurado na parede, fotos polaroid presas com fita adesiva colorida e
// anotações à mão. O checklist do enxoval é um segundo varal: item pronto é
// roupinha colorida no prendedor; item que falta é só o contorno tracejado.
// Sem CDN, sem fonte externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 509 — Maternidade &amp; Bebês · Álbum</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#7a4a2b;padding:0 12px 40px;
 background:#f7e8d2;background-image:radial-gradient(#eed9b8 3px,transparent 3.5px);background-size:34px 34px}
.varal-topo{max-width:960px;margin:0 auto}
.varal-topo svg{display:block;width:100%;height:auto}
.roupinha{transform-origin:top center;animation:balanco 5s ease-in-out infinite alternate}
.roupinha:nth-child(2n){animation-duration:6.5s;animation-delay:-2s}
@keyframes balanco{from{transform:rotate(-2.2deg)}to{transform:rotate(2.2deg)}}
@media(prefers-reduced-motion:reduce){.roupinha{animation:none}}
.album{max-width:920px;margin:-6px auto 0;background:#fffaf0;border-radius:8px 22px 22px 8px;
 box-shadow:0 20px 44px rgba(122,74,43,.35),inset 14px 0 24px -14px rgba(122,74,43,.45);
 padding:34px 40px 40px 64px;position:relative}
.espiral{position:absolute;left:16px;top:24px;bottom:24px;width:22px;
 background-image:radial-gradient(circle at 11px 14px,#f7e8d2 7px,#c9a06b 8px,#fffaf0 10px);
 background-size:22px 54px;background-repeat:repeat-y}
h1{margin:0;font-size:36px}.mao{font-family:'Segoe Print','Bradley Hand',cursive}
.sub{color:#9a7a5c;font-style:italic;margin:6px 0 20px}
.fotos{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:26px;margin:8px 0 6px}
.polaroid{background:#fff;padding:12px 12px 16px;box-shadow:0 8px 20px rgba(122,74,43,.28);position:relative;border-radius:3px}
.polaroid:nth-child(1){transform:rotate(-1.6deg)}.polaroid:nth-child(2){transform:rotate(1.2deg)}
.polaroid:nth-child(3){transform:rotate(-.8deg)}
.fita{position:absolute;top:-13px;left:50%;transform:translateX(-50%) rotate(-3deg);width:96px;height:26px;
 opacity:.82;border-left:2px dashed rgba(255,255,255,.7);border-right:2px dashed rgba(255,255,255,.7)}
.fita-verde{background:#a8c686}.fita-rosa{background:#eeb4c0}.fita-azul{background:#a9c6de}
.janela{background:#fdf6ec;border:1px solid #f0e2cc;min-height:118px;padding:16px 14px;text-align:center}
.numero{font-size:40px;font-weight:bold;line-height:1.05}
.rotulo{color:#9a7a5c;font-size:14px}
.legenda{text-align:center;margin-top:12px;font-size:17px}
h2{margin:30px 0 4px;font-size:24px}
.corda{border-top:3px solid #b98d5f;border-radius:50%;margin:26px 2px 0;position:relative}
.pecas{display:flex;flex-wrap:wrap;gap:14px 18px;padding:0 6px}
.peca{width:104px;text-align:center;font-size:13px;line-height:1.25;position:relative;padding-top:16px}
.peca::before{content:"";position:absolute;top:-3px;left:50%;transform:translateX(-50%);width:9px;height:20px;
 background:#d9a441;border-radius:3px;box-shadow:inset 0 0 0 2px #b98d5f}
.peca .corpo{border-radius:14px 14px 18px 18px;padding:18px 6px 14px;min-height:74px;display:flex;align-items:center;justify-content:center}
.peca.pronta .corpo{color:#fff;font-weight:bold;box-shadow:0 5px 10px rgba(122,74,43,.25)}
.peca.falta .corpo{border:2px dashed #c9a06b;color:#9a7a5c;background:rgba(255,250,240,.6)}
table{width:100%;border-collapse:collapse;margin:8px 0}
td,th{padding:7px 8px;border-bottom:1px dotted #d9bd93;text-align:left}
th{font-variant:small-caps;letter-spacing:1px}
.ressalva{border:2px dashed #c0563b;background:#fdf0e8;padding:13px 17px;border-radius:10px;margin-top:28px}
form{display:flex;gap:12px;flex-wrap:wrap;align-items:end;margin-top:12px}
label{font-size:13px;display:flex;flex-direction:column;gap:4px}
input{font-family:inherit;font-size:16px;padding:8px 10px;border:1px solid #d9bd93;border-radius:8px;background:#fffdf6}
button{font-family:inherit;background:#e08a5a;color:#fff;border:0;padding:11px 20px;border-radius:999px;cursor:pointer;font-size:15px;box-shadow:0 4px 0 #b95f33}
button:active{transform:translateY(3px);box-shadow:0 1px 0 #b95f33}
#resultado-gestacao{font-size:17px;font-weight:bold}
.rodape{margin-top:24px;color:#b98d5f;font-size:13px;font-style:italic}
@media(max-width:640px){.album{padding:26px 18px 34px 48px}h1{font-size:29px}}
</style></head><body>
<div class="varal-topo" aria-hidden="true"><svg viewBox="0 0 960 150">
<path d="M0 18 Q480 96 960 18" fill="none" stroke="#b98d5f" stroke-width="3"/>
<g class="roupinha"><rect x="118" y="34" width="9" height="22" rx="3" fill="#d9a441"/><rect x="152" y="38" width="9" height="22" rx="3" fill="#d9a441"/>
<path d="M104 58 L140 48 L176 58 L190 86 L168 94 L168 132 Q140 142 112 132 L112 94 L90 86 Z" fill="#7fb069"/></g>
<g class="roupinha"><rect x="300" y="56" width="9" height="22" rx="3" fill="#d9a441"/><rect x="332" y="58" width="9" height="22" rx="3" fill="#d9a441"/>
<path d="M292 80 Q320 68 348 80 L348 128 Q320 138 292 128 Z" fill="#eeb4c0"/><circle cx="320" cy="102" r="11" fill="#fffaf0"/></g>
<g class="roupinha"><rect x="466" y="64" width="9" height="22" rx="3" fill="#d9a441"/><rect x="500" y="64" width="9" height="22" rx="3" fill="#d9a441"/>
<path d="M452 88 L488 78 L524 88 L538 114 L516 122 L516 142 Q488 150 460 142 L460 122 L438 114 Z" fill="#7aa5c4"/></g>
<g class="roupinha"><rect x="640" y="56" width="9" height="22" rx="3" fill="#d9a441"/><rect x="672" y="54" width="9" height="22" rx="3" fill="#d9a441"/>
<path d="M632 78 L680 78 L680 104 Q680 126 656 126 Q632 126 632 104 Z" fill="#e0b458"/><path d="M632 92 h48" stroke="#fffaf0" stroke-width="6"/></g>
<g class="roupinha"><rect x="812" y="36" width="9" height="22" rx="3" fill="#d9a441"/><rect x="846" y="32" width="9" height="22" rx="3" fill="#d9a441"/>
<path d="M798 60 L834 50 L870 60 L884 88 L862 96 L862 134 Q834 144 806 134 L806 96 L784 88 Z" fill="#d97b8f"/></g>
</svg></div>
<main class="album"><div class="espiral"></div>
<h1>Álbum do bebê</h1>
<p class="sub">ARA 509 — Maternidade &amp; Bebês · gestação, enxoval, amamentação e primeiros meses, guardados só nesta máquina. Página de exemplo com dados fictícios.</p>

<div class="fotos">
<article class="polaroid"><div class="fita fita-verde"></div>
<div class="janela"><div class="numero" id="semanas">…</div><div class="rotulo" id="gestacao-detalhe"></div></div>
<p class="legenda mao">contando as semanas ♡</p></article>
<article class="polaroid"><div class="fita fita-rosa"></div>
<div class="janela"><div class="numero" id="enxoval-pct">…</div><div class="rotulo" id="enxoval-detalhe"></div></div>
<p class="legenda mao">o enxoval no varal</p></article>
<article class="polaroid"><div class="fita fita-azul"></div>
<div class="janela"><div class="numero" id="mamadas-n">…</div><div class="rotulo" id="mamadas-detalhe"></div></div>
<p class="legenda mao">mamadas &amp; soninhos do dia</p></article>
</div>

<h2>Varal do enxoval</h2>
<p class="rotulo">Roupinha colorida = já temos. Contorno tracejado = ainda falta. (Dados fictícios da demo.)</p>
<div class="corda"></div>
<div class="pecas" id="pecas"></div>

<h2>Primeiros meses — registro do dia</h2>
<table><thead><tr><th>Registro</th><th>Conta do dia</th></tr></thead><tbody>
<tr><td>Mamadas</td><td id="linha-mamadas">…</td></tr>
<tr><td>Sono</td><td id="linha-sono">…</td></tr>
<tr><td>Próxima consulta</td><td id="linha-consulta">…</td></tr>
</tbody></table>
<p class="rotulo">Só contagem do que foi anotado — sem julgar se é muito ou pouco.</p>

<h2>Contar as semanas</h2>
<form id="form-gestacao">
<label>DUM informada<input id="dum" type="date" value="2026-07-07" required></label>
<label>Data de referência<input id="referencia" type="date" value="2026-12-15" required></label>
<button type="submit">Pendurar no álbum</button>
<span id="resultado-gestacao" aria-live="polite"></span>
</form>
<p class="rotulo">Conta de calendário (40 semanas = 280 dias). A DPP do pré-natal é a que vale.</p>

<div class="ressalva"><strong>Ressalva:</strong> <span id="ressalva"></span></div>
<p class="rodape">Álbum gerado localmente pelo ARA 509 · 127.0.0.1:5090 · nenhum dado sai da máquina.</p>
</main>
<script>
var CORES=['#7fb069','#d97b8f','#7aa5c4','#e0b458','#9a86c8','#e08a5a'];
function dur(min){if(min<60)return min+'min';var r=min%60;return Math.floor(min/60)+'h'+(r?(r<10?'0':'')+r:'');}
fetch('/api/demo').then(function(r){return r.json()}).then(function(d){
  var g=d.gestacao;
  document.getElementById('semanas').textContent=g.semanas+' sem. e '+g.diasNaSemana+' d';
  document.getElementById('gestacao-detalhe').textContent=g.trimestre+'º trimestre de calendário · DPP estimada '+g.dpp+' (daqui a '+g.diasAteDpp+' dias)';
  document.getElementById('enxoval-pct').textContent=d.enxoval.percentual.toFixed(1).replace('.',',')+'%';
  document.getElementById('enxoval-detalhe').textContent=d.enxoval.prontos+' de '+d.enxoval.total+' itens prontos';
  document.getElementById('mamadas-n').textContent=d.mamadas.quantidade+' mamadas';
  document.getElementById('mamadas-detalhe').textContent='total '+dur(d.mamadas.totalMin)+' · sono '+dur(d.sono.totalMin)+' em '+d.sono.quantidade+' trechos';
  // varal: reconstrói as peças a partir das categorias/faltas da demo
  document.getElementById('pecas').innerHTML=d.enxoval.itens.map(function(it,i){
    return '<div class="peca '+(it.pronto?'pronta':'falta')+'"><div class="corpo"'+(it.pronto?' style="background:'+CORES[i%CORES.length]+'"':'')+'>'+it.item+'</div></div>';
  }).join('');
  document.getElementById('linha-mamadas').textContent=d.mamadas.quantidade+' registradas · total '+dur(d.mamadas.totalMin)+' · intervalo médio entre inícios '+Math.round(d.mamadas.intervaloMedioMin)+' min · última às '+d.mamadas.ultimaInicio;
  document.getElementById('linha-sono').textContent=d.sono.quantidade+' trechos · total '+dur(d.sono.totalMin)+' · maior trecho '+dur(d.sono.maiorTrechoMin);
  if(d.proximaConsulta){var c=d.proximaConsulta;
    document.getElementById('linha-consulta').textContent=c.tipo+' em '+c.data+' ('+c.local+'), daqui a '+c.diasAte+' dias';}
  document.getElementById('ressalva').textContent=d.ressalva;
});
document.getElementById('form-gestacao').addEventListener('submit',function(ev){
  ev.preventDefault();
  fetch('/api/gestacao',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
    dum:document.getElementById('dum').value,
    referencia:document.getElementById('referencia').value})})
  .then(function(r){return r.json()}).then(function(d){
    document.getElementById('resultado-gestacao').textContent=d.erro?d.erro:
      (d.gestacao.semanas+' semanas e '+d.gestacao.diasNaSemana+' dias · DPP estimada '+d.gestacao.dpp);
  });
});
</script></body></html>
`
