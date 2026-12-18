package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1524 — Family Mediation Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#f9a8d433,transparent),radial-gradient(800px 500px at 110% 110%,#f9a8d422,transparent),#0b0d12;color:#f4f1ea}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e8e2d4;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#f9a8d4,#ffffff);color:#171207}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#cfc8b8;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(280px,440px) 1fr;gap:18px;margin-top:22px}@media(max-width:840px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);margin-top:18px}.grid .card{margin-top:0}
.big{font-size:72px;font-weight:800;line-height:1;color:#f9a8d4}.big small{font-size:22px;color:#cfc8b8}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#cfc8b8;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.row{padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #f9a8d4}
.row .top{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}.row p{margin:6px 0;color:#cfc8b8}
.tag{border:1px solid #f9a8d4;color:#f9a8d4;border-radius:999px;padding:2px 10px;font-size:13px;font-weight:700;white-space:nowrap}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;margin-top:8px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#f9a8d4,#fff)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#0d0f14;color:#f4f1ea;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#f9a8d4,#ffffff);color:#171207;cursor:pointer;margin-top:12px}
.note{color:#bdb4a0;font-size:14px;line-height:1.55;margin-top:16px}ul{line-height:1.6;padding-left:20px}
.tablewrap{display:grid;place-items:center;background:linear-gradient(180deg,#2b1420,#170b12);border:1px solid #f9a8d455;border-radius:18px;padding:20px;box-shadow:inset 0 0 40px #0009}.rtable{position:relative;width:190px;height:190px;border-radius:50%;background:radial-gradient(circle,#f9a8d433,#f9a8d411 65%,transparent);border:2px solid #f9a8d488;display:grid;place-items:center;color:#f9a8d4;font-size:30px}.seat{position:absolute;width:26px;height:26px;border-radius:50%;background:linear-gradient(180deg,#fff,#f9a8d4);box-shadow:0 0 14px #f9a8d488}.s1{top:-13px;left:82px}.s2{top:36px;right:-6px}.s3{bottom:36px;right:-6px}.s4{bottom:-13px;left:82px}.s5{bottom:36px;left:-6px}.s6{top:36px;left:-6px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1524</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><div class="tablewrap"><div class="rtable"><span class="seat s1"></span><span class="seat s2"></span><span class="seat s3"></span><span class="seat s4"></span><span class="seat s5"></span><span class="seat s6"></span><b>♥</b></div></div>
<p class="note" data-i18n="score"></p><div class="big"><span id="score">–</span><small>/100</small></div>
<div class="bar"><i id="scorebar" style="width:0%"></i></div></section>
<section class="card"><h2 data-i18n="metrics"></h2><div class="kpis" id="kpis"></div>
<h2 data-i18n="warnings"></h2><ul id="warnings"></ul>
<h2 data-i18n="steps"></h2><ul id="steps"></ul></section>
</div>
<section class="card"><h2 data-i18n="items"></h2><div id="items"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" aria-label="JSON"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p><p class="note" data-i18n="footer"></p>
</div>
<script id="i18n-data" type="application/json">{"en": {"title": "Family Mediation Planner", "subtitle": "A round-table planner for family mediation sessions: topics by priority, agreement levels, time per topic and ground rules — organized before anyone sits down. Private and offline.", "hero": "Round table", "score": "Score", "metrics": "Indicators", "items": "Items", "warnings": "Warnings", "steps": "Next steps", "try": "Try your own data", "tryhint": "Paste JSON like the example (topics with priority and agreement) and plan locally.", "run": "Analyze locally", "limits": "Honest limits: a session organizer, not legal advice and not mediation itself. Family agreements — especially involving children, support or property — may need a qualified mediator, a lawyer and, in many cases, court approval to be valid. If there is violence or coercion, seek specialized help and local authorities first.", "ok": "Analysis updated.", "err": "Invalid JSON or data.", "none": "None.", "footer": "Local and private · 127.0.0.1 only · no external network", "topics": "Topics", "participants": "Participants", "sessions": "Sessions planned", "agreement": "Mean agreement %", "gaps": "Open gaps", "minutes": "Minutes per topic (avg)", "aligned_s": "aligned", "partial_s": "partial", "contested_s": "contested", "children_professional": "Children are involved — a qualified family mediator/lawyer is strongly recommended.", "low_agreement": "A high-priority topic has low agreement — give it its own session.", "many_topics": "Many topics for the planned sessions — consider adding sessions.", "one_participant": "Only one participant listed — mediation needs all sides at the table.", "set_ground_rules": "Agree ground rules: one voice at a time, no interruptions", "agenda_by_priority": "Follow the agenda by priority, hardest topic with fresh energy", "write_agreements": "Write down every partial agreement before leaving", "review_date": "Set a review date for what was agreed"}, "pt": {"title": "Planejador de Mediação Familiar", "subtitle": "Um planejador de mesa redonda para sessões de mediação familiar: temas por prioridade, níveis de acordo, tempo por tema e regras de convivência — organizado antes de sentar. Privado e offline.", "hero": "Mesa redonda", "score": "Pontuação", "metrics": "Indicadores", "items": "Itens", "warnings": "Alertas", "steps": "Próximos passos", "try": "Teste com seus dados", "tryhint": "Cole JSON como o exemplo (temas com prioridade e acordo) e planeje localmente.", "run": "Analisar localmente", "limits": "Limites honestos: organizador de sessões, não é aconselhamento jurídico nem a própria mediação. Acordos familiares — especialmente envolvendo filhos, pensão ou bens — podem precisar de mediador qualificado, advogado e, em muitos casos, homologação judicial para valer. Se houver violência ou coerção, procure ajuda especializada e as autoridades locais primeiro.", "ok": "Análise atualizada.", "err": "JSON ou dados inválidos.", "none": "Nenhum.", "footer": "Local e privado · só 127.0.0.1 · sem rede externa", "topics": "Temas", "participants": "Participantes", "sessions": "Sessões planejadas", "agreement": "Acordo médio %", "gaps": "Lacunas abertas", "minutes": "Minutos por tema (média)", "aligned_s": "alinhado", "partial_s": "parcial", "contested_s": "contestado", "children_professional": "Há filhos envolvidos — mediador familiar/advogado qualificado é fortemente recomendado.", "low_agreement": "Um tema de alta prioridade tem baixo acordo — dê uma sessão só para ele.", "many_topics": "Muitos temas para as sessões planejadas — considere adicionar sessões.", "one_participant": "Só um participante listado — mediação precisa de todos os lados à mesa.", "set_ground_rules": "Combinem regras: uma voz por vez, sem interrupções", "agenda_by_priority": "Sigam a pauta por prioridade, tema mais difícil com energia fresca", "write_agreements": "Anotem cada acordo parcial antes de sair", "review_date": "Marquem uma data de revisão do que foi combinado"}, "es": {"title": "Planificador de Mediación Familiar", "subtitle": "Un planificador de mesa redonda para sesiones de mediación familiar: temas por prioridad, niveles de acuerdo, tiempo por tema y reglas básicas — organizado antes de sentarse. Privado y sin conexión.", "hero": "Mesa redonda", "score": "Puntuación", "metrics": "Indicadores", "items": "Elementos", "warnings": "Avisos", "steps": "Próximos pasos", "try": "Prueba con tus datos", "tryhint": "Pega JSON como el ejemplo (temas con prioridad y acuerdo) y planifica localmente.", "run": "Analizar localmente", "limits": "Límites honestos: organizador de sesiones, no es asesoramiento jurídico ni la mediación en sí. Los acuerdos familiares — especialmente con hijos, manutención o bienes — pueden necesitar un mediador cualificado, un abogado y, en muchos casos, aprobación judicial para ser válidos. Si hay violencia o coerción, busca ayuda especializada y a las autoridades locales primero.", "ok": "Análisis actualizado.", "err": "JSON o datos no válidos.", "none": "Ninguno.", "footer": "Local y privado · solo 127.0.0.1 · sin red externa", "topics": "Temas", "participants": "Participantes", "sessions": "Sesiones planificadas", "agreement": "Acuerdo medio %", "gaps": "Brechas abiertas", "minutes": "Minutos por tema (media)", "aligned_s": "alineado", "partial_s": "parcial", "contested_s": "disputado", "children_professional": "Hay hijos involucrados — se recomienda encarecidamente un mediador familiar/abogado cualificado.", "low_agreement": "Un tema de alta prioridad tiene bajo acuerdo — dale su propia sesión.", "many_topics": "Muchos temas para las sesiones planificadas — considera añadir sesiones.", "one_participant": "Solo un participante listado — la mediación necesita a todas las partes en la mesa.", "set_ground_rules": "Acuerden reglas básicas: una voz a la vez, sin interrupciones", "agenda_by_priority": "Sigan la agenda por prioridad, el tema más difícil con energía fresca", "write_agreements": "Escriban cada acuerdo parcial antes de salir", "review_date": "Fijen una fecha de revisión de lo acordado"}}</script>
<script>
const I18N=JSON.parse(document.getElementById("i18n-data").textContent);
let lang=localStorage.getItem("ara1524-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang],d=data;
 document.getElementById("score").textContent=d.score;
 document.getElementById("scorebar").style.width=Math.max(0,Math.min(100,d.score))+"%";
 document.getElementById("kpis").innerHTML=d.metrics.map(m=>'<div class="kpi"><span>'+esc(t[m.label]||m.label)+'</span><b>'+esc(m.value)+'</b></div>').join("");
 document.getElementById("warnings").innerHTML=d.warnings.length?d.warnings.map(w=>"<li>"+esc(t[w]||w)+"</li>").join(""):"<li>"+esc(t.none)+"</li>";
 document.getElementById("steps").innerHTML=d.steps.length?d.steps.map(w=>"<li>"+esc(t[w]||w)+"</li>").join(""):"<li>"+esc(t.none)+"</li>";
 document.getElementById("items").innerHTML=d.items.map(it=>'<div class="row"><div class="top"><strong>'+esc(t[it.title]||it.title)+'</strong><span class="tag">'+esc(t[it.status]||it.status)+'</span></div><p>'+esc(it.detail)+'</p><div class="bar"><i style="width:'+Math.max(0,Math.min(100,it.value))+'%"></i></div></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1524-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"participants": 2, "sessions_planned": 3, "children_involved": true, "topics": [{"name": "Weekly schedule with the children", "priority": 5, "agreement": 40}, {"name": "Holidays and birthdays", "priority": 4, "agreement": 70}, {"name": "Shared expenses", "priority": 3, "agreement": 55}, {"name": "School choices", "priority": 2, "agreement": 85}]},null,2);
apply();
</script></body></html>
`
