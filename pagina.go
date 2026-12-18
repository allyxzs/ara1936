package main

// Trilingual page (EN default, PT, ES).
const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1936 — Meal Prep Week Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#f8fafc;
background:radial-gradient(900px 520px at 10% -10%,#fb923c33,transparent),radial-gradient(820px 520px at 112% 112%,#fb923c26,transparent),#07090d;min-height:100vh}
.wrap{max-width:1180px;margin:auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill strong{padding:8px 12px;letter-spacing:.08em}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:700;cursor:pointer}
.pill button.on{background:#fb923c;color:#111827}
h1{font-size:clamp(30px,5vw,54px);margin:22px 0 6px;line-height:1.05}
.sub{color:#cbd5e1;max-width:760px;line-height:1.6;margin:0}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;box-shadow:0 24px 60px rgba(0,0,0,.35)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;margin-top:18px}
.kpi{border-radius:22px;padding:18px;background:linear-gradient(150deg,rgba(255,255,255,.10),rgba(255,255,255,.03));border:1px solid rgba(255,255,255,.13)}
.kpi small{color:#a8b3c2;text-transform:uppercase;letter-spacing:.09em;font-weight:700}
.kpi b{display:block;font-size:44px;margin-top:6px;color:#fb923c}
h2{margin:0 0 14px;font-size:22px}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;align-items:center;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.055);margin-top:10px;border:1px solid rgba(255,255,255,.07)}
.row .d{color:#a8b3c2}.tag{border-radius:999px;padding:4px 12px;font-weight:800;font-size:13px;background:#fb923c2e;color:#fb923c;border:1px solid #fb923c66}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#0b0f16;color:#f1f5f9;padding:14px;font-family:ui-monospace,monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:#fb923c;color:#111827;cursor:pointer;margin-top:12px;font-size:16px}
.note{color:#9fb0c3;font-size:14px;line-height:1.6;margin-top:16px}

.week{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:12px}
.box{border-radius:18px;padding:14px;background:linear-gradient(165deg,rgba(251,146,60,.22),rgba(255,255,255,.04));border:1px solid rgba(251,146,60,.5);min-height:132px}
.box small{color:#fdba74;font-weight:800;letter-spacing:.1em;text-transform:uppercase}
.box b{display:block;font-size:34px;color:#fb923c;margin:8px 0 2px}.box span{color:#e2e8f0;font-size:13px;line-height:1.45;display:block}
.lid{height:10px;border-radius:99px;background:rgba(255,255,255,.28);margin-bottom:12px}

</style></head><body><div class="wrap">
<header><div class="pill"><strong>ARA 1936</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi"><small data-i18n="k1"></small><b id="k1">–</b></div>
<div class="kpi"><small data-i18n="k2"></small><b id="k2">–</b></div>
<div class="kpi"><small data-i18n="k3"></small><b id="k3">–</b></div></div>
<section class="card"><h2 data-i18n="hero"></h2><div id="hero"></div></section>
<section class="card"><h2 data-i18n="results"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" spellcheck="false"></textarea><br>
<button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note" role="status"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en":{"try":"Try your own data","run":"Run planner","results":"Results in detail","ok":"Planner updated with your data.","err":"Invalid JSON or values — check the example format.","title":"Meal Prep Week Planner","hero":"Week of prep containers","subtitle":"Plan the week's meals, aggregate the shopping list and catch storage risks before you cook. Private, offline, trilingual.","k1":"Meals","k2":"Prep minutes","k3":"Shopping items","tryhint":"Paste JSON like the example with meals (day, name, minutes, servings, storage, eat_in_days, ingredients) and plan locally.","limits":"Planning estimates only. Follow official food-safety guidance for cooling, refrigerating and reheating cooked meals.","ok_status":"ok","freeze":"freeze it"},"pt":{"try":"Teste com seus dados","run":"Rodar planejador","results":"Resultados em detalhe","ok":"Planejador atualizado com seus dados.","err":"JSON ou valores inválidos — confira o formato do exemplo.","title":"Planejador Semanal de Marmitas","hero":"Semana de potes de marmita","subtitle":"Planeje as refeições da semana, agregue a lista de compras e detecte riscos de armazenamento antes de cozinhar. Privado, offline, trilíngue.","k1":"Refeições","k2":"Minutos de preparo","k3":"Itens de compra","tryhint":"Cole JSON como o exemplo com meals (day, name, minutes, servings, storage, eat_in_days, ingredients) e planeje localmente.","limits":"Apenas estimativas de planejamento. Siga as orientações oficiais de segurança alimentar para resfriar, refrigerar e reaquecer refeições prontas.","ok_status":"ok","freeze":"congelar"},"es":{"try":"Prueba con tus datos","run":"Ejecutar planificador","results":"Resultados en detalle","ok":"Planificador actualizado con tus datos.","err":"JSON o valores no válidos — revisa el formato del ejemplo.","title":"Planificador Semanal de Preparación de Comidas","hero":"Semana de recipientes","subtitle":"Planifica las comidas de la semana, agrega la lista de compras y detecta riesgos de almacenamiento antes de cocinar. Privado, sin conexión, trilingüe.","k1":"Comidas","k2":"Minutos de preparación","k3":"Artículos de compra","tryhint":"Pega JSON como el ejemplo con meals (day, name, minutes, servings, storage, eat_in_days, ingredients) y planifica localmente.","limits":"Solo estimaciones de planificación. Sigue las indicaciones oficiales de seguridad alimentaria para enfriar, refrigerar y recalentar comidas preparadas.","ok_status":"ok","freeze":"congelar"}};
let lang=localStorage.getItem("ara1936-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 ["k1","k2","k3"].forEach((k,i)=>document.getElementById(k).textContent=data.kpis[i]);
 document.getElementById("hero").innerHTML=heroHTML(data.rows,t);
 document.getElementById("rows").innerHTML=data.rows.map(r=>
  '<div class="row"><strong>'+esc(r.name)+'</strong><span class="d">'+esc(r.detail)+'</span><span class="tag">'+esc(t[r.tag]||r.tag)+'</span></div>').join("");}

function heroHTML(rows,t){return '<div class="week">'+rows.map(r=>
 '<div class="box"><div class="lid"></div><small>'+esc(r.name.split(" · ")[0])+'</small><b>'+r.value+'</b><span>'+esc(r.name.split(" · ").slice(1).join(" · "))+'</span><span>'+esc(t[r.tag]||r.tag)+'</span></div>').join("")+'</div>';}

document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1936-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{
 const r=await fetch("/api/prep",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw new Error(await r.text()); data=await r.json(); render();
 document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({"meals": [{"day": "Mon", "name": "Lentil soup", "minutes": 40, "servings": 4, "storage": "fridge", "eat_in_days": 1, "ingredients": [{"name": "lentils", "qty": 400, "unit": "g"}, {"name": "carrot", "qty": 200, "unit": "g"}]}, {"day": "Wed", "name": "Chicken trays", "minutes": 45, "servings": 4, "storage": "freezer", "eat_in_days": 5, "ingredients": [{"name": "chicken", "qty": 800, "unit": "g"}, {"name": "potato", "qty": 600, "unit": "g"}]}]},null,2);
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();}).catch(()=>apply());
apply();
</script></body></html>
`
