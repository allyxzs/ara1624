package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1624 — Photosynthesis Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#22d3ee33,transparent),radial-gradient(800px 500px at 110% 110%,#4ade802b,transparent),#070d16;color:#eef6ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbeafe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#4ade80);color:#0b1220}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#a9c3d9;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1fr minmax(300px,460px);gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:36px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.motif{width:100%;height:auto;display:block}
.wall{position:relative;display:flex;height:230px;border-radius:20px;overflow:hidden;border:1px solid rgba(255,255,255,.25)}
.wall .band{flex:1}.wall .hot{background:linear-gradient(180deg,#ef4444,#22d3ee)}
.wall .slab{background:repeating-linear-gradient(45deg,#334155 0 14px,#1e293b 14px 28px)}
.wall .cold{background:linear-gradient(180deg,#38bdf8,#1d4ed8)}
.wall .arrows{position:absolute;inset:0;display:flex;align-items:center;justify-content:center;font-size:54px;letter-spacing:38px;color:#fff;text-shadow:0 0 18px #000}
.cellblob{position:relative;height:300px;border-radius:46% 54% 58% 42%/52% 44% 56% 48%;background:radial-gradient(circle at 35% 30%,#22d3ee55,rgba(255,255,255,.06) 65%);border:3px solid #22d3ee;overflow:hidden}
.cellblob .org{position:absolute;border-radius:50%;opacity:.92}
.cellblob .nucleus{left:40%;top:36%;width:74px;height:74px;background:#22d3ee;box-shadow:inset 0 0 0 14px rgba(0,0,0,.25)}
.helix{max-height:320px}
.big{font-size:clamp(44px,7vw,68px);font-weight:800;line-height:1.05;overflow-wrap:anywhere}
.unit{color:#22d3ee;font-size:24px;font-weight:700}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:clamp(24px,4vw,34px);display:block;overflow-wrap:anywhere}
.kpi span{color:#a9c3d9;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #22d3ee}
.row .note{color:#a9c3d9;flex-basis:100%}
textarea{width:100%;min-height:120px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050b13;color:#eef6ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#4ade80);color:#0b1220;cursor:pointer;margin-top:12px}
.note{color:#93aec4;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1624</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><svg class="motif" viewBox="0 0 640 240" role="img"><line x1="70" y1="18" x2="110" y2="86" stroke='#facc15' stroke-width="6" stroke-linecap="round" opacity=".8"/><line x1="96" y1="18" x2="136" y2="86" stroke='#facc15' stroke-width="6" stroke-linecap="round" opacity=".8"/><line x1="122" y1="18" x2="162" y2="86" stroke='#facc15' stroke-width="6" stroke-linecap="round" opacity=".8"/><line x1="148" y1="18" x2="188" y2="86" stroke='#facc15' stroke-width="6" stroke-linecap="round" opacity=".8"/><line x1="174" y1="18" x2="214" y2="86" stroke='#facc15' stroke-width="6" stroke-linecap="round" opacity=".8"/><line x1="200" y1="18" x2="240" y2="86" stroke='#facc15' stroke-width="6" stroke-linecap="round" opacity=".8"/><path d="M120 205 C140 90 300 35 545 40 C530 165 380 225 120 205 Z" fill='#4ade80' opacity=".9"/><path d="M135 200 C280 140 420 95 535 48" fill="none" stroke='#06281a' stroke-width="7" stroke-linecap="round"/><circle cx="90" cy="42" r="30" fill='#facc15'/></svg>
<p class="note" data-i18n="headline"></p>
<div class="big"><span id="headline">–</span> <span class="unit" id="headline-unit"></span></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis" id="kpis"></div>
<h2 data-i18n="details"></h2><div id="rows"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en": {"title": "Photosynthesis Lab", "subtitle": "Light, CO2, temperature and water pull on one leaf — find which factor limits it.", "hero": "Leaf light chamber", "headline": "Assimilation rate", "indicators": "Indicators", "details": "Details", "try": "Try your own input", "tryhint": "Paste JSON with light_umol, co2_ppm, temp_c, water_percent and analyze locally.", "analyze": "Analyze", "limits": "Honest limits: A teaching model with generic response curves: species, leaf age, nutrients and acclimation shift real rates a lot, and night respiration is ignored. Not a crop-yield forecast or agronomic advice; for production decisions consult an agronomist.", "ok": "Analysis updated.", "err": "Invalid JSON or input values.", "m1": "Assimilation rate", "m2": "Oxygen per day", "m3": "Glucose per day", "m4": "Limiting factor efficiency", "r1": "Light efficiency", "r2": "CO2 efficiency", "r3": "Temperature efficiency", "r4": "Water efficiency", "r5": "Limiting factor", "light": "light", "co2": "CO2", "temperature": "temperature", "water": "water"}, "pt": {"title": "Laboratório de Fotossíntese", "subtitle": "Luz, CO2, temperatura e água puxam uma folha — descubra qual fator a limita.", "hero": "Câmara de luz da folha", "headline": "Taxa de assimilação", "indicators": "Indicadores", "details": "Detalhes", "try": "Teste sua própria entrada", "tryhint": "Cole JSON com light_umol, co2_ppm, temp_c, water_percent e analise localmente.", "analyze": "Analisar", "limits": "Limites honestos: Modelo de ensino com curvas genéricas: espécie, idade da folha, nutrientes e aclimatação mudam muito as taxas reais, e a respiração noturna é ignorada. Não é previsão de produtividade nem conselho agronômico; para decisões de produção consulte um agrônomo.", "ok": "Análise atualizada.", "err": "JSON ou valores de entrada inválidos.", "m1": "Taxa de assimilação", "m2": "Oxigênio por dia", "m3": "Glicose por dia", "m4": "Eficiência do fator limitante", "r1": "Eficiência da luz", "r2": "Eficiência do CO2", "r3": "Eficiência da temperatura", "r4": "Eficiência da água", "r5": "Fator limitante", "light": "luz", "co2": "CO2", "temperature": "temperatura", "water": "água"}, "es": {"title": "Laboratorio de Fotosíntesis", "subtitle": "Luz, CO2, temperatura y agua tiran de una hoja: descubre qué factor la limita.", "hero": "Cámara de luz de la hoja", "headline": "Tasa de asimilación", "indicators": "Indicadores", "details": "Detalles", "try": "Prueba tu propia entrada", "tryhint": "Pega JSON con light_umol, co2_ppm, temp_c, water_percent y analiza localmente.", "analyze": "Analizar", "limits": "Límites honestos: Modelo de enseñanza con curvas genéricas: especie, edad de la hoja, nutrientes y aclimatación cambian mucho las tasas reales, y se ignora la respiración nocturna. No es pronóstico de rendimiento ni consejo agronómico; para decisiones de producción consulta a un agrónomo.", "ok": "Análisis actualizado.", "err": "JSON o valores de entrada no válidos.", "m1": "Tasa de asimilación", "m2": "Oxígeno por día", "m3": "Glucosa por día", "m4": "Eficiencia del factor limitante", "r1": "Eficiencia de la luz", "r2": "Eficiencia del CO2", "r3": "Eficiencia de la temperatura", "r4": "Eficiencia del agua", "r5": "Factor limitante", "light": "luz", "co2": "CO2", "temperature": "temperatura", "water": "agua"}};
let lang=localStorage.getItem("ara1624-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function fmt(v){if(typeof v!=="number")return String(v);
 return v.toLocaleString(lang==="pt"?"pt-BR":lang,{maximumFractionDigits:2});}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 document.getElementById("headline").textContent=fmt(data.headline);
 document.getElementById("headline-unit").textContent=data.headline_unit||"";
 document.getElementById("kpis").innerHTML=data.metrics.map(m=>
  '<div class="kpi"><span>'+(t[m.id]||m.id)+'</span><b>'+fmt(m.value)+' <small>'+(m.unit||"")+'</small></b></div>').join("");
 document.getElementById("rows").innerHTML=data.rows.map(r=>
  '<div class="row"><strong>'+(t[r.id]||r.id)+'</strong><span>'+(r.value_key?(t[r.value_key]||r.value):fmt(r.value))+' '+(r.unit||"")+'</span>'+
  (r.note_id?'<span class="note">'+(t[r.note_id]||"")+'</span>':"")+'</div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1624-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"light_umol": 800, "co2_ppm": 420, "temp_c": 24, "water_percent": 75},null,2);
apply();
</script></body></html>`
