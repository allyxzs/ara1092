package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1092 — Sanitation Atlas</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#07384a,transparent),radial-gradient(820px 520px at 112% 112%,#06303d,transparent),#04141d;color:#e6fbff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c9f2fd;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#35d3f4,#2dd4bf);color:#03222e}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9fd3e4;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.grid{display:grid;grid-template-columns:1.5fr 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.map{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:16px}
.tile{border-radius:20px;padding:16px;border:1px solid rgba(255,255,255,.22);cursor:pointer;text-align:left;color:#e6fbff;font:inherit;min-height:132px}
.tile.sel{outline:3px solid #35d3f4;outline-offset:2px}
.tile b{display:block;font-size:17px;margin-bottom:8px}.tile .big{font-size:34px;font-weight:800;line-height:1}
.tile small{display:block;color:#d6f3fc;margin-top:8px;line-height:1.45}
.bar{height:8px;border-radius:99px;background:rgba(255,255,255,.18);margin-top:7px;overflow:hidden}.bar i{display:block;height:100%;border-radius:99px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block}.kpi span{color:#9fd3e4;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.gap{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #35d3f4}
.gap.critical{border-color:#f87171}.gap.attention{border-color:#fbbf24}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#031019;color:#e6fbff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#35d3f4,#2dd4bf);color:#03222e;cursor:pointer;margin-top:12px}
.note{color:#8fc3d6;font-size:14px;line-height:1.55;margin-top:18px}
.detail{margin-top:14px;padding:14px 16px;border-radius:16px;background:rgba(53,211,244,.1);border:1px solid rgba(53,211,244,.35);line-height:1.6}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1092</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="map"></h2>
<div class="pill" role="group">
<button data-metric="priority" data-i18n="metric_priority"></button>
<button data-metric="water" data-i18n="metric_water"></button>
<button data-metric="sewage" data-i18n="metric_sewage"></button>
<button data-metric="loss" data-i18n="metric_loss"></button></div>
<div class="map" id="map"></div>
<div class="detail" id="detail"></div>
<p class="note" data-i18n="legend"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="places"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="watercov"></span><b id="k-water">–</b></div>
<div class="kpi"><span data-i18n="sewagecov"></span><b id="k-sewage">–</b></div>
<div class="kpi"><span data-i18n="meanloss"></span><b id="k-loss">–</b></div></div>
<p class="note"><span data-i18n="worst"></span>: <strong id="worst">–</strong><br>
<span data-i18n="homes_without_water"></span>: <strong id="k-wgap">–</strong><br>
<span data-i18n="homes_without_sewage"></span>: <strong id="k-sgap">–</strong></p>
<h2 data-i18n="gaplist"></h2><div id="gaps"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="mapbtn"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Sanitation Atlas",subtitle:"A local map of sanitation data and places: water and sewage coverage, distribution losses and the households still left out, neighborhood by neighborhood — private and offline.",map:"Neighborhood map",metric_priority:"Priority",metric_water:"Water",metric_sewage:"Sewage",metric_loss:"Losses",indicators:"Indicators",places:"Neighborhoods",watercov:"Water coverage",sewagecov:"Sewage coverage",meanloss:"Mean losses",gaplist:"Largest gaps",water:"water",sewage:"sewage",loss:"losses",priority:"priority",homes_without_water:"Homes without water",homes_without_sewage:"Homes without sewage",worst:"Highest priority",try:"Map your neighborhoods",tryhint:"Paste JSON like the example ({\"neighborhoods\":[...]}) and map locally. Click a tile for details; switch the metric to recolor the map.",mapbtn:"Map",limits:"Honest limits: demo data is fictional. This is a local organizer of figures you provide; it does not replace the official sanitation utility, regulator or public-health authority, and its priority score is an illustrative ranking, not an official plan.",consolidated:"consolidated",improving:"improving",attention:"attention",critical:"critical",ok:"Map updated.",err:"Invalid JSON or neighborhoods.",legend:"Priority score weights the sewage gap (45%), water gap (35%) and losses (20%). Tile color follows the selected metric.",selected:"Selected",households:"households",septic:"septic tanks"},
pt:{title:"Atlas de Saneamento",subtitle:"Mapa local de dados e lugares de saneamento: cobertura de água e esgoto, perdas na distribuição e os domicílios ainda de fora, bairro a bairro — privado e offline.",map:"Mapa por bairro",metric_priority:"Prioridade",metric_water:"Água",metric_sewage:"Esgoto",metric_loss:"Perdas",indicators:"Indicadores",places:"Bairros",watercov:"Cobertura de água",sewagecov:"Cobertura de esgoto",meanloss:"Perdas médias",gaplist:"Maiores vazios",water:"água",sewage:"esgoto",loss:"perdas",priority:"prioridade",homes_without_water:"Domicílios sem água",homes_without_sewage:"Domicílios sem esgoto",worst:"Maior prioridade",try:"Mapeie seus bairros",tryhint:"Cole JSON como o exemplo ({\"neighborhoods\":[...]}) e mapeie localmente. Clique num bloco para detalhes; troque a métrica para recolorir o mapa.",mapbtn:"Mapear",limits:"Limites honestos: os dados da demo são fictícios. É um organizador local dos números que você fornece; não substitui a concessionária, o regulador nem a autoridade de saúde pública, e o índice de prioridade é um ranking ilustrativo, não um plano oficial.",consolidated:"consolidado",improving:"melhorando",attention:"atenção",critical:"crítico",ok:"Mapa atualizado.",err:"JSON ou bairros inválidos.",legend:"O índice de prioridade pesa o vazio de esgoto (45%), o de água (35%) e as perdas (20%). A cor do bloco segue a métrica escolhida.",selected:"Selecionado",households:"domicílios",septic:"fossas sépticas"},
es:{title:"Atlas de Saneamiento",subtitle:"Mapa local de datos y lugares de saneamiento: cobertura de agua y alcantarillado, pérdidas en la distribución y los hogares aún excluidos, barrio a barrio — privado y sin conexión.",map:"Mapa por barrio",metric_priority:"Prioridad",metric_water:"Agua",metric_sewage:"Alcantarillado",metric_loss:"Pérdidas",indicators:"Indicadores",places:"Barrios",watercov:"Cobertura de agua",sewagecov:"Cobertura de alcantarillado",meanloss:"Pérdidas medias",gaplist:"Mayores vacíos",water:"agua",sewage:"alcantarillado",loss:"pérdidas",priority:"prioridad",homes_without_water:"Hogares sin agua",homes_without_sewage:"Hogares sin alcantarillado",worst:"Mayor prioridad",try:"Mapea tus barrios",tryhint:"Pega JSON como el ejemplo ({\"neighborhoods\":[...]}) y mapea localmente. Haz clic en un bloque para ver detalles; cambia la métrica para recolorear el mapa.",mapbtn:"Mapear",limits:"Límites honestos: los datos de la demo son ficticios. Es un organizador local de las cifras que aportas; no sustituye a la empresa de saneamiento, al regulador ni a la autoridad de salud pública, y el índice de prioridad es una clasificación ilustrativa, no un plan oficial.",consolidated:"consolidado",improving:"mejorando",attention:"atención",critical:"crítico",ok:"Mapa actualizado.",err:"JSON o barrios no válidos.",legend:"El índice de prioridad pondera el vacío de alcantarillado (45%), el de agua (35%) y las pérdidas (20%). El color del bloque sigue la métrica elegida.",selected:"Seleccionado",households:"hogares",septic:"fosas sépticas"}};
let lang=localStorage.getItem("ara1092-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, metric="priority", sel=0;
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function tileColor(r){
 let v = metric==="priority"?r.priority_score:metric==="water"?100-r.water_coverage_pct:metric==="sewage"?100-r.sewage_coverage_pct:r.loss_pct;
 if(v>=40)return "linear-gradient(150deg,rgba(248,113,113,.55),rgba(127,29,29,.45))";
 if(v>=25)return "linear-gradient(150deg,rgba(251,191,36,.5),rgba(120,53,15,.45))";
 if(v>=12)return "linear-gradient(150deg,rgba(53,211,244,.45),rgba(8,74,110,.5))";
 return "linear-gradient(150deg,rgba(45,212,191,.5),rgba(4,80,70,.5))";}
function metricVal(r){
 if(metric==="priority")return r.priority_score.toFixed(1);
 if(metric==="water")return r.water_coverage_pct.toFixed(0)+"%";
 if(metric==="sewage")return r.sewage_coverage_pct.toFixed(0)+"%";
 return r.loss_pct.toFixed(0)+"%";}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 document.querySelectorAll("[data-metric]").forEach(b=>b.classList.toggle("on",b.dataset.metric===metric));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 if(sel>=d.reports.length)sel=0;
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-water").textContent=d.water_coverage_pct+"%";
 document.getElementById("k-sewage").textContent=d.sewage_coverage_pct+"%";
 document.getElementById("k-loss").textContent=d.mean_loss_pct+"%";
 document.getElementById("worst").textContent=d.worst_place;
 document.getElementById("k-wgap").textContent=d.water_gap_households;
 document.getElementById("k-sgap").textContent=d.sewage_gap_households;
 document.getElementById("map").innerHTML=d.reports.map((r,i)=>
  '<button class="tile'+(i===sel?" sel":"")+'" data-i="'+i+'" style="background:'+tileColor(r)+'"><b>'+esc(r.name)+'</b><span class="big">'+metricVal(r)+'</span>'+
  '<small>'+t.water+' '+r.water_coverage_pct+'% · '+t.sewage+' '+r.sewage_coverage_pct+'% · '+t.loss+' '+r.loss_pct+'%</small>'+
  '<span class="bar"><i style="width:'+r.water_coverage_pct+'%;background:#35d3f4"></i></span>'+
  '<span class="bar"><i style="width:'+r.sewage_coverage_pct+'%;background:#2dd4bf"></i></span></button>').join("");
 document.querySelectorAll(".tile").forEach(el=>el.onclick=()=>{sel=+el.dataset.i;render();});
 const r=d.reports[sel];
 document.getElementById("detail").innerHTML="<strong>"+t.selected+": "+esc(r.name)+"</strong> · "+r.households+" "+t.households+" · "+t.water+" "+r.water_coverage_pct+"% · "+t.sewage+" "+r.sewage_coverage_pct+"% · "+t.loss+" "+r.loss_pct+"% · "+t.septic+" "+r.septic_tank_pct+"% · "+t.priority+" "+r.priority_score+" ("+t[r.status]+")";
 document.getElementById("gaps").innerHTML=d.gaps.map(g=>'<div class="gap '+g.status+'"><strong>'+esc(g.name)+'</strong><span>'+t[g.status]+' · '+t.priority+' '+g.priority_score+' · '+g.sewage_gap_households+' '+t.households+'</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1092-lang",lang);apply();});
document.querySelectorAll("[data-metric]").forEach(b=>b.onclick=()=>{metric=b.dataset.metric;apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/map",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({neighborhoods:[{name:"Lagoa Seca",households:1120,water_coverage_pct:63,sewage_coverage_pct:29,loss_pct:44,septic_tank_pct:41},{name:"Centro Alto",households:4200,water_coverage_pct:98,sewage_coverage_pct:94,loss_pct:12,septic_tank_pct:2}]},null,2);
apply();
</script></body></html>`
