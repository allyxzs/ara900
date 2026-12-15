package main

// Página da central de despacho ferroviário: quadro escuro de latão e
// madeira, um trilho por agente com dormentes, sinais luminosos e a
// tabela de horários. Os blocos vêm da API local (/api/demo ou
// /api/planejar) — nada de CDN, fonte externa ou rede.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 900 — Central de Despacho</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;background:#101812;color:#f2e4c4;font-family:Georgia,'Times New Roman',serif;
    background-image:radial-gradient(circle at 20% 0,#1d2c22 0,transparent 55%),radial-gradient(circle at 90% 100%,#1a261e 0,transparent 50%)}
  .quadro{max-width:980px;margin:28px auto;padding:26px 30px 30px;border:6px solid #4a3421;border-radius:10px;
    background:linear-gradient(180deg,#1b2a20,#14201a);box-shadow:0 18px 50px rgba(0,0,0,.55),inset 0 0 0 2px #c9a45c}
  .placa{text-align:center;border-bottom:2px solid #c9a45c;padding-bottom:14px;margin-bottom:8px}
  .placa h1{margin:0;font-size:30px;letter-spacing:3px;text-transform:uppercase;color:#f2e4c4}
  .placa p{margin:6px 0 0;font-style:italic;color:#b9c7b4}
  .aviso{font-family:ui-monospace,Menlo,monospace;font-size:12.5px;color:#e8cf9a;background:rgba(201,164,92,.12);
    border:1px dashed #c9a45c;border-radius:6px;padding:8px 12px;margin:14px 0}
  .trilho-linha{display:grid;grid-template-columns:96px 1fr 44px;align-items:center;gap:12px;margin:16px 0}
  .agente{font-size:17px;letter-spacing:1px}
  .agente small{display:block;font-family:ui-monospace,monospace;font-size:11px;color:#8fa793}
  .trilho{position:relative;height:46px;border-radius:4px;background:
    repeating-linear-gradient(90deg,transparent 0 14px,rgba(61,44,28,.9) 14px 18px),
    linear-gradient(180deg,transparent 12px,#7d8f80 12px 15px,transparent 15px 30px,#7d8f80 30px 33px,transparent 33px)}
  .vagao{position:absolute;top:7px;height:32px;border-radius:5px;color:#fff8e7;font-family:ui-monospace,monospace;
    font-size:12px;display:flex;align-items:center;justify-content:center;min-width:30px;
    box-shadow:inset 0 -6px 0 rgba(0,0,0,.25);border:1px solid rgba(0,0,0,.5)}
  .vagao.critica{outline:2px solid #f2e4c4;outline-offset:1px}
  .sinal{display:flex;flex-direction:column;gap:5px;align-items:center;background:#0c120e;border:2px solid #33473a;
    border-radius:14px;padding:7px 0}
  .luz{width:15px;height:15px;border-radius:50%;background:#2a352c}
  .luz.verde{background:#57c46a;box-shadow:0 0 10px #57c46a}
  .luz.amarelo{background:#e8b93c;box-shadow:0 0 10px #e8b93c}
  .luz.vermelho{background:#d14b3f;box-shadow:0 0 10px #d14b3f}
  table{width:100%;border-collapse:collapse;margin-top:20px;font-family:ui-monospace,monospace;font-size:13px}
  th{color:#c9a45c;text-align:left;border-bottom:2px solid #c9a45c;padding:6px 8px;letter-spacing:1px}
  td{padding:6px 8px;border-bottom:1px solid #2c3f33;color:#e9e2cd}
  .resumo{display:flex;gap:26px;flex-wrap:wrap;margin-top:16px;font-family:ui-monospace,monospace;font-size:13.5px}
  .resumo b{color:#e8cf9a}
  h2{letter-spacing:2px;text-transform:uppercase;font-size:16px;color:#c9a45c;margin:28px 0 10px}
  textarea{width:100%;min-height:170px;background:#0c120e;color:#d8e6cf;border:1px solid #33473a;border-radius:6px;
    font-family:ui-monospace,monospace;font-size:12.5px;padding:10px}
  button{margin-top:10px;background:#c8433c;color:#fff8e7;border:2px solid #7d2620;border-radius:6px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:9px 22px;cursor:pointer}
  button:hover{background:#d9534a}
  .erro{color:#ff9d8f;font-family:ui-monospace,monospace;font-size:13px;margin-top:8px;white-space:pre-wrap}
  footer{margin-top:24px;font-size:12.5px;color:#8fa793;font-style:italic;text-align:center}
</style>
</head>
<body>
<div class="quadro">
  <div class="placa">
    <h1>Central de Despacho · ARA 900</h1>
    <p>Orquestrador Multiagente — cada agente no seu trilho, nenhuma tarefa fora do horário.</p>
  </div>
  <div class="aviso">⚠ Simulação local com agentes simulados (sem IA): o escalonamento é calculado de verdade
  nesta máquina, mas nenhuma tarefa é executada e nada sai daqui (127.0.0.1:9000).</div>
  <div id="trilhos"></div>
  <div class="resumo" id="resumo"></div>
  <table><thead><tr><th>Trem</th><th>Tarefa</th><th>Agente</th><th>Partida</th><th>Chegada</th><th>Depende de</th></tr></thead>
  <tbody id="tabela"></tbody></table>

  <h2>Despachar outro plano</h2>
  <p style="color:#b9c7b4;font-size:14.5px">Edite o JSON (agentes com capacidades e velocidade; tarefas com
  duração e dependências) e puxe a alavanca:</p>
  <textarea id="plano" spellcheck="false"></textarea>
  <button id="despachar">Puxar a alavanca</button>
  <div class="erro" id="erro"></div>
  <footer>Quadro de horários gerado localmente · borda clara = caminho crítico · sinal verde = trilho livre no fim do plano</footer>
</div>
<script>
const cores=['#c8433c','#2e6f8e','#3f7d4e','#b07d2b','#7a4a8e','#2b7a78'];
const planoExemplo={agentes:[
 {nome:'Alfa',capacidades:['pesquisa','escrita'],velocidade:1.2},
 {nome:'Bravo',capacidades:['dados','codigo'],velocidade:1.0},
 {nome:'Charlie',capacidades:['revisao','escrita'],velocidade:0.9},
 {nome:'Delta',capacidades:['dados','visual'],velocidade:1.1}],
 tarefas:[
 {id:'T1',titulo:'Coletar fontes',capacidade:'pesquisa',duracao_min:40,depende_de:[]},
 {id:'T2',titulo:'Inventariar dados',capacidade:'dados',duracao_min:25,depende_de:[]},
 {id:'T3',titulo:'Analisar dados',capacidade:'dados',duracao_min:50,depende_de:['T1','T2']},
 {id:'T4',titulo:'Protótipo do painel',capacidade:'codigo',duracao_min:60,depende_de:['T3']},
 {id:'T5',titulo:'Gráficos do relatório',capacidade:'visual',duracao_min:35,depende_de:['T3']},
 {id:'T6',titulo:'Escrever o texto',capacidade:'escrita',duracao_min:45,depende_de:['T3']},
 {id:'T7',titulo:'Revisar tudo',capacidade:'revisao',duracao_min:30,depende_de:['T4','T5','T6']},
 {id:'T8',titulo:'Publicar',capacidade:'escrita',duracao_min:15,depende_de:['T7']}]};
document.getElementById('plano').value=JSON.stringify(planoExemplo,null,1);
function desenhar(r){
  const agentes=r.utilizacao.map(u=>u.agente);
  const cor={}; agentes.forEach((a,i)=>cor[a]=cores[i%cores.length]);
  document.getElementById('trilhos').innerHTML=agentes.map(nome=>{
    const u=r.utilizacao.find(x=>x.agente===nome);
    const vagoes=r.atribuicoes.filter(a=>a.agente===nome).map(a=>
      '<div class="vagao'+(a.no_caminho_critico?' critica':'')+'" title="'+a.titulo+' · '+a.inicio_min+'–'+a.fim_min+' min" style="left:'+
      (a.inicio_min/r.makespan_min*100)+'%;width:'+(a.duracao_efetiva_min/r.makespan_min*100)+'%;background:'+cor[nome]+'">'+a.tarefa+'</div>').join('');
    const luz=u.utilizacao_pct>=85?'vermelho':(u.utilizacao_pct>=55?'amarelo':'verde');
    return '<div class="trilho-linha"><div class="agente">'+nome+'<small>'+u.utilizacao_pct.toFixed(1)+'% ocupado</small></div>'+
      '<div class="trilho">'+vagoes+'</div><div class="sinal"><div class="luz '+(luz==='vermelho'?'vermelho':'')+'"></div>'+
      '<div class="luz '+(luz==='amarelo'?'amarelo':'')+'"></div><div class="luz '+(luz==='verde'?'verde':'')+'"></div></div></div>';
  }).join('');
  document.getElementById('resumo').innerHTML=
    '<span>Makespan <b>'+r.makespan_min+' min</b></span><span>Caminho crítico <b>'+r.caminho_critico.join(' → ')+
    '</b> ('+r.duracao_caminho_critico_min+' min nominais)</span><span>Tarefas <b>'+r.atribuicoes.length+'</b></span>';
  document.getElementById('tabela').innerHTML=r.atribuicoes.map(a=>'<tr><td>'+a.tarefa+(a.no_caminho_critico?' *':'')+
    '</td><td>'+a.titulo+'</td><td>'+a.agente+'</td><td>'+a.inicio_min+' min</td><td>'+a.fim_min+' min</td><td>'+
    (a.depende_de.join(', ')||'—')+'</td></tr>').join('');
}
async function carregar(){
  const r=await fetch('/api/demo'); desenhar(await r.json());
}
document.getElementById('despachar').onclick=async()=>{
  const erro=document.getElementById('erro'); erro.textContent='';
  let corpo;
  try{ corpo=JSON.parse(document.getElementById('plano').value); }
  catch(e){ erro.textContent='JSON inválido: '+e.message; return; }
  const r=await fetch('/api/planejar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  const dados=await r.json();
  if(!r.ok){ erro.textContent='O despacho recusou: '+(dados.erro||r.status); return; }
  desenhar(dados);
};
carregar();
</script>
</body>
</html>
`
