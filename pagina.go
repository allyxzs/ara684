package main

// Interface-objeto: gravador cassete de mesa — corpo de plástico
// marrom-escuro, fita com etiqueta de papel pautado, dois carretéis
// que giram ao repetir, contador mecânico e botões grandes REC/PLAY/
// STOP. A lista de faixas da etiqueta é a sequência de passos.

func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 684 — Gravador de Fluxos</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#e8dcc0;
background:#241d18;min-height:100vh}
header{text-align:center;padding:18px 10px 0}h1{margin:0;font-size:31px;letter-spacing:1px}
.sub{color:#a08b6d;margin:4px 0 0;font-style:italic}
.deck{max-width:1040px;margin:16px auto 0;background:linear-gradient(#4a3b30,#33291f);
border:4px solid #171210;border-radius:22px;padding:22px;box-shadow:0 14px 30px #000a}
.fita{background:#3a2f28;border:3px solid #171210;border-radius:18px;padding:16px 20px 10px;position:relative}
.etiqueta{background:#f2e4c4;color:#33291d;border-radius:10px;padding:0 0 12px;overflow:hidden}
.faixa-titulo{background:#b3402e;color:#fff3e0;text-align:center;padding:8px;font-size:19px;letter-spacing:1px}
.janela{margin:16px auto 6px;width:min(560px,92%);height:118px;background:#241d18;border-radius:59px;
display:flex;align-items:center;justify-content:space-between;padding:0 34px;position:relative}
.janela:before{content:"";position:absolute;left:118px;right:118px;top:50%;height:16px;margin-top:-8px;background:#0f0c0a}
.carretel{width:86px;height:86px;border-radius:50%;background:#171210;position:relative;flex:none}
.carretel i{position:absolute;left:50%;top:6px;width:12px;height:74px;margin-left:-6px;border-radius:6px;background:#f2e4c4}
.carretel i:nth-child(2){transform:rotate(60deg)}.carretel i:nth-child(3){transform:rotate(120deg)}
.carretel b{position:absolute;left:50%;top:50%;width:28px;height:28px;margin:-14px;border-radius:50%;background:#b3402e}
.tocando .carretel{animation:gira 1.6s linear infinite}
.gravando .carretel{animation:gira 2.6s linear infinite reverse}
@keyframes gira{to{transform:rotate(360deg)}}
.placar{text-align:center;color:#5d4a33;font-family:'Courier New',monospace;font-size:14px}
.trapezio{margin:8px auto 0;width:min(520px,90%);height:44px;background:#2e251f;
clip-path:polygon(8% 0,92% 0,100% 100%,0 100%)}
.parafuso{position:absolute;width:16px;height:16px;border-radius:50%;background:#171210}
.parafuso:before{content:"";position:absolute;left:2px;right:2px;top:7px;height:2px;background:#8a7a63}
.controles{display:flex;gap:14px;justify-content:center;align-items:flex-end;margin-top:20px;flex-wrap:wrap}
.tecla{font:inherit;font-weight:bold;letter-spacing:2px;border:3px solid #171210;border-radius:10px;
padding:16px 26px;cursor:pointer;color:#fff3e0;box-shadow:0 6px 0 #171210}
.tecla:active{transform:translateY(4px);box-shadow:0 2px 0 #171210}
#rec{background:#b3402e}#play{background:#2e6b34}#stop{background:#5d4a33}
#rec .ponto{display:inline-block;width:12px;height:12px;border-radius:50%;background:#fff3e0;margin-right:8px}
.gravando #rec .ponto{animation:pisca .8s steps(2) infinite}
@keyframes pisca{50%{opacity:.25}}
.contador{background:#171210;color:#e8dcc0;font-family:'Courier New',monospace;font-size:22px;
letter-spacing:4px;padding:10px 16px;border-radius:8px;border:2px inset #5d4a33}
main{max-width:1040px;margin:0 auto;padding:18px 14px 38px;display:grid;grid-template-columns:1.1fr .9fr;gap:16px}
@media(max-width:760px){main{grid-template-columns:1fr}}
.cartao{background:#f2e4c4;color:#33291d;border-radius:6px;padding:16px;box-shadow:5px 5px 0 #0006}
.cartao h2{margin:0 0 10px;font-size:17px;text-transform:uppercase;letter-spacing:1px}
.faixa{border-bottom:1px dashed #b99b63;padding:8px 0;font-size:14px;position:relative}
.faixa .meta{color:#6d5c43;font-size:13px}
.selo{float:right;border:3px double currentColor;border-radius:4px;padding:0 8px;font-weight:bold;
font-size:12px;letter-spacing:1px;transform:rotate(3deg)}
.selo.ok{color:#2e6b34}.selo.falha{color:#b3402e}.selo.pulado{color:#6d5c43}
label{display:block;font-size:14px;margin:10px 0 3px}
select,input,textarea{width:100%;font:inherit;font-size:14px;border:2px solid #8a6d3b;border-radius:4px;
background:#fffdf6;padding:8px;color:#33291d}
textarea{min-height:230px;font-family:'Courier New',monospace;font-size:12px}
.nota{font-size:13px;color:#6d5c43;font-style:italic}
code{font-family:'Courier New',monospace;font-size:12px}
.linha{display:flex;gap:10px;flex-wrap:wrap;margin-top:12px}
button.menor{background:#3a2f28;color:#f2e4c4;border:2px solid #171210;border-radius:8px;
padding:9px 14px;font:inherit;font-weight:bold;cursor:pointer}
</style></head><body>
<header><h1>📼 Gravador de Fluxos</h1>
<p class="sub">ARA 684 · ações gravadas e repetidas como automação — 127.0.0.1:6840, repetição simulada</p></header>
<section class="deck" id="deck" aria-label="Gravador cassete">
<div class="fita">
<span class="parafuso" style="left:12px;top:12px"></span>
<span class="parafuso" style="right:12px;top:12px"></span>
<span class="parafuso" style="left:12px;bottom:12px"></span>
<span class="parafuso" style="right:12px;bottom:12px"></span>
<div class="etiqueta">
<div class="faixa-titulo" id="titulo-fita">carregando a fita…</div>
<div class="janela" aria-hidden="true">
<div class="carretel"><i></i><i></i><i></i><b></b></div>
<div class="carretel"><i></i><i></i><i></i><b></b></div>
</div>
<div class="placar" id="placar">—</div>
</div>
<div class="trapezio"></div>
</div>
<div class="controles">
<button class="tecla" id="rec"><span class="ponto"></span>REC</button>
<button class="tecla" id="play">▶ PLAY</button>
<button class="tecla" id="stop">■ STOP</button>
<div class="contador" id="contador" aria-label="Contador da fita">0000</div>
</div>
<p class="nota" style="text-align:center;color:#a08b6d">REC grava o passo do formulário no fim da fita ·
PLAY repete em simulação (nenhum aplicativo é controlado) · STOP para os carretéis</p>
</section>
<main>
<section class="cartao"><h2>Lista de faixas — relatório da repetição</h2>
<div id="relatorio"></div>
<p class="nota" id="variaveis"></p></section>
<section class="cartao"><h2>Gravar um passo novo</h2>
<label for="acao">Ação</label>
<select id="acao">
<option>abrir</option><option>clicar</option><option selected>digitar</option>
<option>enviar_tecla</option><option>selecionar</option><option>rolar</option>
<option>conferir</option><option>extrair</option><option>esperar</option></select>
<label for="alvo">Alvo (campo, botão, tela…)</label>
<input id="alvo" value="#observacao">
<label for="texto">Texto / opção / tecla / valor esperado</label>
<input id="texto" value="conferido pela manhã">
<label for="condicao">Condição (opcional: variavel, variavel==valor)</label>
<input id="condicao" placeholder="protocolo">
<p class="nota">Use <code>{{variavel}}</code> no alvo ou no texto. Segredos
(senha, token…) saem sempre mascarados (••••).</p>
<h2 style="margin-top:18px">A fita (JSON do fluxo)</h2>
<textarea id="fluxo" aria-label="JSON do fluxo"></textarea>
<div class="linha">
<button class="menor" id="validar">Conferir a fita</button>
<button class="menor" id="demo">Fita de demonstração</button>
</div>
<p class="nota" id="aviso"></p>
</section>
</main>
<script>
const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const deck=document.getElementById('deck');
let contador=0,timer=null;
function girar(classe,segundos){
  deck.classList.remove('tocando','gravando');
  void deck.offsetWidth;
  deck.classList.add(classe);
  clearInterval(timer);
  timer=setInterval(()=>{contador+=7;
    document.getElementById('contador').textContent=String(contador%10000).padStart(4,'0');},90);
  setTimeout(parar,segundos*1000);
}
function parar(){deck.classList.remove('tocando','gravando');clearInterval(timer);}
document.getElementById('stop').onclick=parar;
function mostrarRelatorio(r){
  document.getElementById('titulo-fita').textContent='ARA 684 · '+r.nome;
  document.getElementById('placar').textContent=r.total_passos+' passos · '+r.ok+' ok · '+
    r.falhas+' falhas · '+r.pulados+' pulados · '+r.duracao_total_ms+'ms simulados';
  document.getElementById('relatorio').innerHTML=r.passos.map((p,i)=>
   '<div class="faixa"><span class="selo '+p.status+'">'+p.status.toUpperCase()+'</span>'+
   '<b>'+(i+1)+'. '+esc(p.id)+'</b> · '+esc(p.acao)+(p.alvo?' · '+esc(p.alvo):'')+
   '<div class="meta">'+esc(p.detalhe)+' · '+p.duracao_ms+'ms (relógio '+p.relogio_ms+'ms)</div></div>'
  ).join('');
  document.getElementById('variaveis').textContent='Variáveis no fim da fita: '+
    Object.entries(r.variaveis_finais).map(([k,v])=>k+'='+v).join(' · ')+' — '+r.aviso;
}
function lerFluxo(){
  try{return JSON.parse(document.getElementById('fluxo').value);}
  catch(e){document.getElementById('aviso').textContent='⚠️ JSON inválido: '+e.message;return null;}
}
async function chamar(rota,corpo){
  const r=await fetch(rota,{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify(corpo)});
  return r.json();
}
document.getElementById('play').onclick=async()=>{
  const fluxo=lerFluxo();if(!fluxo)return;
  girar('tocando',2.4);
  const d=await chamar('/api/repetir',fluxo);
  if(d.erro){parar();document.getElementById('aviso').textContent='⚠️ '+d.erro;return;}
  mostrarRelatorio(d);
  document.getElementById('aviso').textContent=d.sucesso?
    '✅ Fita tocou inteira na simulação.':'⚠️ A fita falhou em algum passo — veja a lista de faixas.';
};
document.getElementById('rec').onclick=()=>{
  const fluxo=lerFluxo();if(!fluxo)return;
  const acao=document.getElementById('acao').value;
  const alvo=document.getElementById('alvo').value.trim();
  const texto=document.getElementById('texto').value;
  const passo={id:'passo-'+(fluxo.passos.length+1),acao:acao};
  if(acao!=='esperar')passo.alvo=alvo;
  passo.parametros={};
  if(acao==='digitar')passo.parametros.texto=texto;
  if(acao==='selecionar')passo.parametros.opcao=texto;
  if(acao==='enviar_tecla')passo.parametros.tecla=texto||'Enter';
  if(acao==='conferir'){passo.parametros.esperado=texto;passo.parametros.encontrado_simulado=texto;}
  if(acao==='extrair'){passo.parametros.salvar_como='extraido';passo.parametros.valor_simulado=texto;}
  if(acao==='esperar'){delete passo.parametros;passo.espera_ms=500;}
  if(!Object.keys(passo.parametros||{}).length&&acao!=='esperar')delete passo.parametros;
  const cond=document.getElementById('condicao').value.trim();
  if(cond)passo.se=cond;
  fluxo.passos.push(passo);
  document.getElementById('fluxo').value=JSON.stringify(fluxo,null,2);
  girar('gravando',1.2);
  document.getElementById('aviso').textContent='● Gravado: '+passo.id+' ('+acao+'). Aperte PLAY para repetir.';
};
document.getElementById('validar').onclick=async()=>{
  const fluxo=lerFluxo();if(!fluxo)return;
  const d=await chamar('/api/validar',fluxo);
  document.getElementById('aviso').textContent=d.erro?'⚠️ '+d.erro:
    '✅ Fita válida: '+d.total_passos+' passos, variáveis '+d.variaveis.join(', ')+
    ', duração estimada '+d.duracao_estimada_ms+'ms.'+
    (d.avisos&&d.avisos.length?' Avisos: '+d.avisos.join(' · '):'');
};
async function carregarDemo(){
  const d=await (await fetch('/api/demo')).json();
  document.getElementById('fluxo').value=JSON.stringify(d.fluxo,null,2);
  mostrarRelatorio(d.relatorio);
}
document.getElementById('demo').onclick=carregarDemo;
carregarDemo();
</script></body></html>
`
}
