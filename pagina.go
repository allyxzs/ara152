package main

// Página web — grafite escuro, vidro, neon âmbar; esfera herói com sliders de luz.
const pagina = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 152 · Desenho Essencial</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#f3ead8;
background:radial-gradient(900px 520px at 88% -10%,#4a3408 0,transparent 60%),
radial-gradient(700px 500px at -10% 110%,#33270c 0,transparent 55%),#100e0a}
header{display:flex;justify-content:space-between;align-items:center;padding:20px 28px;flex-wrap:wrap;gap:12px}
.logo{font-weight:800;font-size:22px}.logo b{color:#f5b942}
nav{display:flex;gap:8px}nav a{color:#f3ead8;text-decoration:none;padding:8px 16px;border:1px solid #ffffff2a;
border-radius:999px;background:#ffffff10}nav a.on{background:#f5b942;color:#241a02;font-weight:700;border-color:#f5b942}
main{max-width:1180px;margin:0 auto;padding:8px 24px 44px}
.card{background:#ffffff0d;border:1px solid #ffffff1f;border-radius:26px;padding:24px;backdrop-filter:blur(14px);
box-shadow:0 18px 50px #00000066;margin-bottom:20px}
h1{font-size:clamp(30px,4.5vw,52px);margin:0 0 8px;line-height:1.05}h1 span{color:#f5b942}
.sub{color:#cfc0a4}.big{font-size:56px;font-weight:800;line-height:1}
.grid{display:grid;grid-template-columns:1.2fr 1fr;gap:20px}@media(max-width:880px){.grid{grid-template-columns:1fr}}
button{background:#f5b942;color:#241a02;border:0;border-radius:999px;padding:12px 24px;font-weight:800;cursor:pointer;font-size:16px}
select,input[type=number]{background:#201a10;color:#f3ead8;border:1px solid #ffffff2a;border-radius:12px;padding:10px}
input[type=range]{width:100%;accent-color:#f5b942}
label{display:block;margin:16px 0 6px;color:#cfc0a4;font-size:14px}
label b{color:#f5b942;font-size:18px}
.valores{display:flex;gap:6px;margin:14px 0}.valores div{flex:1;height:64px;border-radius:12px;
display:flex;align-items:flex-end;justify-content:center;padding-bottom:6px;font-size:13px;font-weight:700}
.ex{display:flex;gap:12px;align-items:flex-start;padding:12px 14px;border-radius:16px;background:#ffffff08;margin:8px 0}
.ex small{color:#cfc0a4;display:block}.ex .min{margin-left:auto;color:#f5b942;font-weight:800;white-space:nowrap}
.pill{display:inline-block;padding:3px 12px;border-radius:999px;background:#f5b94226;color:#ffd27a;font-size:13px}
</style></head><body>
<header><div class="logo">ARA <b>152</b> · Desenho Essencial</div>
<nav><a class="on" href="#luz">Luz &amp; sombra</a><a href="#exercicios">Exercícios</a><a href="#api">API</a></nav></header>
<main>
<section class="grid" id="luz">
<div class="card">
<h1>Veja a luz <span>antes</span> de desenhar.</h1>
<p class="sub">Observação, formas e sombra para começar: mova a luz e observe o destaque,
o terminador e a sombra projetada da esfera.</p>
<svg viewBox="0 0 520 400" style="width:100%" aria-label="Esfera sombreada">
<defs><radialGradient id="esfera" cx="68%" cy="32%" r="78%">
<stop offset="0%" stop-color="#fdf6e3"/><stop offset="35%" stop-color="#d9c9a3"/>
<stop offset="70%" stop-color="#6b5d43"/><stop offset="100%" stop-color="#241d12"/>
</radialGradient></defs>
<ellipse id="sombra" cx="300" cy="348" rx="170" ry="26" fill="#000" opacity=".55"/>
<circle cx="240" cy="205" r="140" fill="url(#esfera)"/>
<g id="sol"><circle r="17" fill="#f5b942"/><circle r="27" fill="none" stroke="#f5b942" stroke-opacity=".4" stroke-width="3"/></g>
</svg>
<div class="valores" id="valores"></div>
<p class="sub">Escala de 5 valores: 1 = luz · 3 = meio-tom · 5 = sombra.</p>
</div>
<div class="card">
<h2>Posição da luz</h2>
<label>Direção da luz <b id="angulo-v">45°</b> <span class="sub">(0° direita · 90° topo · 180° esquerda)</span></label>
<input type="range" id="angulo" min="0" max="360" value="45">
<label>Elevação <b id="elevacao-v">35°</b> <span class="sub">(baixa = sombra longa e dramática)</span></label>
<input type="range" id="elevacao" min="5" max="85" value="35">
<p style="margin-top:22px"><span class="big" id="sombra-raios">–</span>
<span class="pill">raios de sombra projetada</span></p>
<p class="sub" id="leitura"></p>
<p>Contraste: <strong id="contraste"></strong></p>
<h2 style="margin-top:28px">Plano de exercícios</h2>
<label>Minutos de estudo</label><input type="number" id="minutos" value="30" min="10" max="240">
<label>Nível</label><select id="nivel"><option value="iniciante">Iniciante</option>
<option value="intermediario">Intermediário</option><option value="avancado">Avançado</option></select>
<p><button id="montar">Montar plano</button> <span class="sub" id="progresso"></span></p>
</div></section>
<section class="card" id="exercicios"><h2>Exercícios de formas</h2><div id="plano"></div></section>
<section class="card" id="api"><h2>API local</h2>
<p class="sub">GET /api/health · GET /api/demo · POST /api/estudo — só em 127.0.0.1:1520.</p></section>
</main>
<script>
const $=id=>document.getElementById(id);
let timer=null;
function desenharLuz(luz){
  const g=document.getElementById('esfera');
  g.setAttribute('cx',(50+luz.destaque_x*38)+'%');
  g.setAttribute('cy',(50+luz.destaque_y*38)+'%');
  const rad=luz.angulo_graus*Math.PI/180;
  const sol=$('sol');
  sol.setAttribute('transform','translate('+(240+Math.cos(rad)*205)+' '+(205-Math.sin(rad)*168)+')');
  const sombra=$('sombra');
  const comp=Math.min(300,90+luz.sombra_raios*70);
  sombra.setAttribute('rx',comp);
  sombra.setAttribute('cx',240-Math.cos(rad)*luz.sombra_raios*55);
  sombra.setAttribute('opacity',Math.max(.25,.7-luz.elevacao_graus/160));
  $('sombra-raios').textContent=luz.sombra_raios.toFixed(2).replace('.',',');
  $('contraste').textContent=luz.contraste;
  $('leitura').textContent=luz.leitura;
  $('valores').innerHTML=luz.valores.map((v,i)=>
    '<div style="background:'+v+';color:'+(i<3?'#241a02':'#f3ead8')+'">'+(i+1)+'</div>').join('');
}
function desenharPlano(plano){
  $('plano').innerHTML=plano.map(e=>'<div class="ex"><input type="checkbox" class="feito">'+
    '<div><strong>'+e.nome+'</strong> <span class="pill">'+e.forma+'</span>'+
    '<small>'+e.objetivo+' — '+e.dica+'</small></div><span class="min">'+e.minutos+' min</span></div>').join('');
  const atualizar=()=>{
    const c=[...document.querySelectorAll('.feito')];
    $('progresso').textContent=c.filter(x=>x.checked).length+'/'+c.length+' exercícios feitos';
  };
  document.querySelectorAll('.feito').forEach(x=>x.onchange=atualizar);atualizar();
}
async function estudar(){
  const r=await fetch('/api/estudo',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({angulo:+$('angulo').value,elevacao:+$('elevacao').value,
      minutos:+$('minutos').value,nivel:$('nivel').value})});
  const d=await r.json();if(d.erro){alert(d.erro);return;}
  desenharLuz(d.luz);desenharPlano(d.plano);
}
['angulo','elevacao'].forEach(id=>$(id).oninput=()=>{
  $('angulo-v').textContent=$('angulo').value+'°';
  $('elevacao-v').textContent=$('elevacao').value+'°';
  clearTimeout(timer);timer=setTimeout(estudar,120);
});
$('montar').onclick=estudar;
fetch('/api/demo').then(r=>r.json()).then(d=>{desenharLuz(d.luz);desenharPlano(d.plano);});
</script></body></html>
`
