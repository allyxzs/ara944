package main

// Página do laboratório forense: bancada escura de metal, mesa de luz acesa
// com fotos marcadas de caneta vermelha (círculos numerados), prancheta de
// evidências ao lado, saquinhos de evidência na prateleira e o carimbo da
// ressalva. Tudo local: dados de /api/demo e /api/analisar, sem CDN.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 944 — Laboratório Forense</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;background:#101512;color:#e9e2cd;font-family:Georgia,'Times New Roman',serif;
    background-image:repeating-linear-gradient(0deg,transparent 0 46px,rgba(255,255,255,.025) 46px 47px),
      radial-gradient(circle at 50% -10%,#223028 0,transparent 55%)}
  .bancada{max-width:1060px;margin:24px auto;padding:0 18px 34px}
  .placa{position:relative;text-align:center;border:2px solid #5a6b60;border-radius:8px;padding:16px 20px 12px;
    background:linear-gradient(180deg,#24332b,#1a261f);box-shadow:0 10px 30px rgba(0,0,0,.5)}
  .placa:before,.placa:after{content:"";position:absolute;top:10px;width:11px;height:11px;border-radius:50%;
    background:radial-gradient(circle at 35% 35%,#d8e6cf,#5a6b60 70%)}
  .placa:before{left:12px}.placa:after{right:12px}
  .placa h1{margin:0;font-size:28px;letter-spacing:3px;text-transform:uppercase}
  .placa p{margin:6px 0 0;font-style:italic;color:#b9c7b4}
  .prateleira{display:flex;gap:12px;margin:16px 0 4px;flex-wrap:wrap}
  .saquinho{flex:1;min-width:180px;background:rgba(216,230,207,.08);border:1px dashed #8fa793;border-radius:4px;
    padding:8px 12px;font-family:ui-monospace,Menlo,monospace;font-size:12px;color:#cfe0c8}
  .saquinho b{color:#e8cf9a;letter-spacing:1px}
  .mesa-e-prancheta{display:grid;grid-template-columns:1fr 340px;gap:20px;margin-top:14px}
  @media(max-width:820px){.mesa-e-prancheta{grid-template-columns:1fr}}
  .mesa-de-luz{position:relative;border:10px solid #33473a;border-radius:12px;padding:26px 18px 20px;
    background:radial-gradient(ellipse at 50% 42%,#f4f7e8 0,#e3ecd4 55%,#c9d8b8 100%);
    box-shadow:0 0 60px rgba(220,240,200,.35),inset 0 0 40px rgba(120,150,110,.35)}
  .mesa-de-luz:before{content:"MESA DE LUZ · 9440";position:absolute;top:6px;left:14px;
    font-family:ui-monospace,monospace;font-size:11px;letter-spacing:2px;color:#5a6b60}
  .regua{position:absolute;left:0;right:0;bottom:0;height:16px;border-top:1px solid #9db38f;
    background:repeating-linear-gradient(90deg,#8fa793 0 1px,transparent 1px 24px);opacity:.55}
  .fotos{display:flex;gap:18px;flex-wrap:wrap;justify-content:center}
  .foto{position:relative;width:196px;background:#fdfbf4;padding:10px 10px 8px;cursor:pointer;
    box-shadow:0 8px 22px rgba(40,60,40,.35);transition:transform .15s}
  .foto:nth-child(1){transform:rotate(-2.4deg)} .foto:nth-child(2){transform:rotate(1.6deg)}
  .foto:nth-child(3){transform:rotate(-1.1deg)}
  .foto:hover,.foto.selecionada{transform:rotate(0) scale(1.04);outline:3px solid #d14b3f}
  .foto:before{content:"";position:absolute;top:-11px;left:50%;transform:translateX(-50%) rotate(-2deg);
    width:74px;height:22px;background:rgba(232,217,160,.75);border-left:1px dashed #c9b978;border-right:1px dashed #c9b978}
  .foto .retrato{position:relative;height:168px;overflow:hidden;background:#2b3a42}
  .foto .legenda{font-family:ui-monospace,monospace;font-size:11.5px;color:#3a4438;margin-top:7px;line-height:1.45}
  .foto .escore{font-size:21px;font-weight:bold}
  .marcacao{position:absolute;width:27px;height:27px;border:2.6px solid #d14b3f;border-radius:50%;
    color:#d14b3f;font-family:ui-monospace,monospace;font-weight:bold;font-size:14px;
    display:flex;align-items:center;justify-content:center;background:rgba(255,255,255,.18);
    transform:rotate(-7deg)}
  .carimbo{position:absolute;right:16px;bottom:26px;transform:rotate(-9deg);border:3px double #a33327;
    color:#a33327;border-radius:5px;padding:5px 12px;font-family:ui-monospace,monospace;font-weight:bold;
    font-size:14px;letter-spacing:1px;background:rgba(253,251,244,.55);pointer-events:none}
  .prancheta{background:linear-gradient(180deg,#6b4a2c,#573b21);border-radius:10px;padding:34px 14px 16px;
    position:relative;box-shadow:0 14px 34px rgba(0,0,0,.5)}
  .prancheta:before{content:"";position:absolute;top:-8px;left:50%;transform:translateX(-50%);width:110px;height:30px;
    background:linear-gradient(180deg,#c8ccd0,#8d9299);border-radius:7px;box-shadow:0 3px 8px rgba(0,0,0,.4)}
  .papel{background:#f7f2df;color:#2e332a;border-radius:3px;padding:16px 16px 12px;
    background-image:repeating-linear-gradient(0deg,transparent 0 25px,rgba(90,107,96,.16) 25px 26px);
    font-family:ui-monospace,Menlo,monospace;font-size:12.5px;line-height:26px}
  .papel h2{margin:0 0 2px;font-family:Georgia,serif;font-size:17px;letter-spacing:1px}
  .papel .classif{color:#a33327;font-weight:bold}
  .evidencia{margin:8px 0;line-height:1.5}
  .evidencia .num{display:inline-flex;width:20px;height:20px;border:2px solid #d14b3f;border-radius:50%;
    color:#d14b3f;align-items:center;justify-content:center;font-weight:bold;font-size:12px;margin-right:6px}
  .barra{height:9px;background:#ddd3b4;border-radius:5px;overflow:hidden;margin:3px 0 2px 28px}
  .barra i{display:block;height:100%}
  .evidencia small{color:#5a6b60;display:block;margin-left:28px;line-height:1.45}
  .controles{margin-top:20px;border:2px solid #33473a;border-radius:10px;padding:18px 20px;background:#17211d}
  .controles h2{margin:0 0 4px;font-size:17px;letter-spacing:2px;text-transform:uppercase;color:#c9a45c}
  .controles p{color:#b9c7b4;font-size:14px;margin:4px 0 14px}
  .grade{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:12px 22px;
    font-family:ui-monospace,monospace;font-size:12.5px}
  .grade label{display:block;color:#d8e6cf}
  .grade input[type=range]{width:100%;accent-color:#d14b3f}
  .grade .valor{color:#e8cf9a}
  button{margin-top:16px;background:#a33327;color:#fff8e7;border:2px solid #6e2018;border-radius:6px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:9px 22px;cursor:pointer}
  button:hover{background:#bf3d2f}
  .erro{color:#ff9d8f;font-family:ui-monospace,monospace;font-size:13px;margin-top:8px;white-space:pre-wrap}
  .ressalva{margin-top:18px;border:1px dashed #c9a45c;background:rgba(201,164,92,.1);color:#e8cf9a;
    border-radius:6px;padding:11px 14px;font-size:13.5px;line-height:1.55}
  footer{margin-top:18px;text-align:center;font-style:italic;color:#8fa793;font-size:12.5px}
</style>
</head>
<body>
<div class="bancada">
  <div class="placa">
    <h1>Laboratório Forense · ARA 944</h1>
    <p>Detecção de deepfakes com evidências marcadas na foto — sinal não é veredito.</p>
  </div>
  <div class="prateleira">
    <div class="saquinho"><b>EVIDÊNCIA A</b> · entrevista de estúdio<br>procedural limpa · lacre 944-A</div>
    <div class="saquinho"><b>EVIDÊNCIA B</b> · depoimento viral<br>procedural com artefatos · lacre 944-B</div>
    <div class="saquinho"><b>EVIDÊNCIA C</b> · foto de rua<br>reencodificada · lacre 944-C</div>
  </div>

  <div class="mesa-e-prancheta">
    <div class="mesa-de-luz">
      <div class="fotos" id="fotos"></div>
      <div class="carimbo">NÃO PROVA AUTENTICIDADE</div>
      <div class="regua"></div>
    </div>
    <div class="prancheta"><div class="papel" id="prancheta">acendendo a mesa de luz…</div></div>
  </div>

  <div class="controles">
    <h2>Sintetizar outra amostra na bancada</h2>
    <p>Arraste os sinais e coloque a amostra procedural na mesa de luz: os quadros são
    gerados aqui e analisados pela API local (<code>POST /api/analisar</code>).</p>
    <div class="grade">
      <label>Assimetria de luz <span class="valor" id="v-luz"></span>
        <input type="range" id="s-luz" min="0" max="60" value="34"></label>
      <label>Borra de borda <span class="valor" id="v-borda"></span>
        <input type="range" id="s-borda" min="0" max="70" value="42"></label>
      <label>Piscadas por minuto <span class="valor" id="v-piscar"></span>
        <input type="range" id="s-piscar" min="0" max="40" value="2"></label>
      <label>Ruído de fundo instável <span class="valor" id="v-ruido"></span>
        <input type="range" id="s-ruido" min="0" max="60" value="30"></label>
      <label>Blocos de compressão <span class="valor" id="v-bloco"></span>
        <input type="range" id="s-bloco" min="0" max="90" value="55"></label>
      <label><input type="checkbox" id="s-meta"> tem metadados e assinatura de procedência</label>
    </div>
    <button id="analisar">Colocar na mesa de luz</button>
    <div class="erro" id="erro"></div>
  </div>

  <div class="ressalva" id="ressalva"></div>
  <footer>bancada local em 127.0.0.1:9440 · mídia procedural de brinquedo · nenhuma foto real, nenhuma rede</footer>
</div>
<script>
let relatorios=[];
const posicoes=[[16,18],[118,26],[66,96],[8,118],[126,116],[88,52]];
const coresNivel={alto:'#d14b3f',moderado:'#c9930a',baixo:'#3f7d4e',nao_aplicavel:'#8fa793'};
function retrato(r){
  const luz=r.evidencias.find(e=>e.sinal==='luz').subescore;
  const olho=r.evidencias.find(e=>e.sinal==='piscar');
  const olhoDir=(olho&&olho.nivel==='alto')?3:7;
  return '<svg width="176" height="168" viewBox="0 0 176 168">'
    +'<rect width="176" height="168" fill="#2b3a42"/>'
    +'<ellipse cx="88" cy="86" rx="46" ry="58" fill="#d9b48f"/>'
    +'<path d="M88 28 a46 58 0 0 1 0 116 z" fill="rgba(60,40,20,'+(0.08+luz/220)+')"/>'
    +'<ellipse cx="70" cy="76" rx="8" ry="7" fill="#fff"/><ellipse cx="106" cy="76" rx="8" ry="'+olhoDir+'" fill="#fff"/>'
    +'<circle cx="70" cy="76" r="3.2" fill="#26303a"/><circle cx="106" cy="76" r="3.2" fill="#26303a"/>'
    +'<path d="M58 62 q12 -7 24 0 M94 62 q12 -7 24 0" stroke="#5a4030" stroke-width="3" fill="none"/>'
    +'<path d="M88 84 q-5 16 3 20" stroke="#b98d63" stroke-width="3" fill="none"/>'
    +'<path d="M72 122 q16 9 32 0" stroke="#9c5a4a" stroke-width="4" fill="none" stroke-linecap="round"/>'
    +'<path d="M42 52 q46 -42 92 0 q-6 -30 -46 -32 q-40 2 -46 32" fill="#3a2e26"/></svg>';
}
function desenharFotos(){
  document.getElementById('fotos').innerHTML=relatorios.map((r,i)=>{
    const marcas=r.evidencias.map((ev,j)=> ev.nivel==='alto'||ev.nivel==='moderado'
      ? '<span class="marcacao" style="left:'+posicoes[j][0]+'px;top:'+posicoes[j][1]+'px" title="'+ev.rotulo+'">'+(j+1)+'</span>' : '').join('');
    return '<div class="foto" data-i="'+i+'"><div class="retrato">'+retrato(r)+marcas+'</div>'
      +'<div class="legenda">'+r.nome+'<br><span class="escore" style="color:'+coresNivel[r.escore>=60?'alto':r.escore>=30?'moderado':'baixo']+'">'
      +r.escore.toFixed(1)+'/100</span> · '+r.tipo+' · '+r.quadros+' quadros</div></div>';
  }).join('');
  document.querySelectorAll('.foto').forEach(f=>f.onclick=()=>selecionar(+f.dataset.i));
}
function selecionar(i){
  document.querySelectorAll('.foto').forEach((f,j)=>f.classList.toggle('selecionada',i===j));
  const r=relatorios[i];
  document.getElementById('prancheta').innerHTML='<h2>Ficha de evidências</h2>'
    +r.nome+'<br>escore <b>'+r.escore.toFixed(1)+'/100</b> · <span class="classif">'+r.classificacao+'</span>'
    +r.evidencias.map((ev,j)=>'<div class="evidencia"><span class="num">'+(j+1)+'</span><b>'+ev.rotulo+'</b> · '
      +ev.subescore.toFixed(1)+' (peso '+ev.peso+', '+ev.nivel+')'
      +'<div class="barra"><i style="width:'+ev.subescore+'%;background:'+coresNivel[ev.nivel]+'"></i></div>'
      +'<small>'+ev.valor_medido.toFixed(1)+' '+ev.unidade+' — '+ev.descricao+'</small></div>').join('');
}
async function carregar(){
  const r=await fetch('/api/demo'); const dados=await r.json();
  relatorios=dados.relatorios;
  document.getElementById('ressalva').textContent=dados.ressalva;
  desenharFotos(); selecionar(0);
}
function sincronizar(){
  const pares=[['luz','%'],['borda','%'],['piscar','/min'],['ruido','%'],['bloco','%']];
  pares.forEach(([id,un])=>document.getElementById('v-'+id).textContent=
    document.getElementById('s-'+id).value+un);
}
document.querySelectorAll('input[type=range]').forEach(s=>s.oninput=sincronizar);
sincronizar();
document.getElementById('analisar').onclick=async()=>{
  const erro=document.getElementById('erro'); erro.textContent='';
  const luz=+document.getElementById('s-luz').value/100;
  const borra=+document.getElementById('s-borda').value/100;
  const piscarMin=+document.getElementById('s-piscar').value;
  const ruido=+document.getElementById('s-ruido').value/100;
  const bloco=+document.getElementById('s-bloco').value/100;
  const meta=document.getElementById('s-meta').checked;
  const periodo=piscarMin>0?Math.max(6,Math.round(600/piscarMin)):100000;
  const quadros=[];
  for(let i=0;i<120;i++){
    const olho=(i%periodo===periodo-1)?0.12:0.95;
    quadros.push({t_ms:i*100,
      luz_esquerda:0.55+luz/2+0.05*Math.sin(i*2.1), luz_direita:0.55-luz/2-0.05*Math.sin(i*2.1),
      borda_nitidez:Math.max(0.05,0.9-borra+0.12*Math.sin(i*1.7)*borra*2),
      olho_aberto_esq:olho, olho_aberto_dir:olho,
      ruido_fundo:0.2+ruido*Math.abs(Math.sin(i*2.3)),
      compressao_blocos:Math.min(0.98,bloco+0.1*Math.sin(i*1.1))});
  }
  const amostra={nome:'Amostra sintetizada na bancada',tipo:'video',quadros:quadros,
    metadados:{origem_declarada:'bancada do laboratório',tem_metadados:meta,
      assinatura_procedencia:meta,reencodificacoes:meta?1:4}};
  const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify(amostra)});
  const dados=await r.json();
  if(!r.ok){ erro.textContent='O laboratório recusou: '+(dados.erro||r.status); return; }
  relatorios=[dados.relatorios[0]].concat(relatorios.slice(0,2));
  desenharFotos(); selecionar(0);
};
carregar();
</script>
</body>
</html>
`
