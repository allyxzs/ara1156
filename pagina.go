package main

import (
	"encoding/json"
	"strings"
)

// pageHTML renders the trilingual page; the i18n dictionaries come from
// i18n.go so page and CLI share the exact same strings.
func pageHTML() string {
	raw, _ := json.Marshal(I18N)
	return strings.Replace(pageTemplate, "__I18N__", string(raw), 1)
}

const pageTemplate = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1156 — Children's Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#0b3b3f,transparent),radial-gradient(820px 520px at 112% 112%,#083a4a,transparent),#04181c;color:#e6fbf7}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#bdf3ea;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2dd4bf,#22d3ee);color:#03252b}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#9fd8d2;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);margin-top:18px}
.sea{position:relative;border-radius:22px;overflow:hidden;background:linear-gradient(180deg,#07333d,#052a33 55%,#04303a);min-height:300px}
.sea svg.waves{position:absolute;inset:auto 0 0 0;width:100%;height:72%}
.buoys{position:relative;display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px;padding:26px 20px 90px}
.buoy{text-align:center;background:rgba(255,255,255,.09);border:1px solid rgba(45,212,191,.45);border-radius:20px;padding:16px 10px 14px;backdrop-filter:blur(8px);cursor:pointer;color:#e6fbf7}
.buoy .ring{width:62px;height:62px;margin:0 auto 10px;border-radius:50%;border:13px solid #2dd4bf;background:#ecfeff;box-shadow:0 10px 24px rgba(0,0,0,.35);display:flex;align-items:center;justify-content:center;font-weight:800;color:#065f5b;font-size:20px}
.buoy:nth-child(2) .ring{border-color:#22d3ee}.buoy:nth-child(3) .ring{border-color:#5eead4}
.buoy:nth-child(4) .ring{border-color:#38bdf8}.buoy:nth-child(5) .ring{border-color:#fb7185}
.buoy:nth-child(6) .ring{border-color:#facc15}
.buoy b{display:block;font-size:16px}.buoy span{color:#9fd8d2;font-size:13px}
.buoy.sel{outline:2px solid #2dd4bf;background:rgba(45,212,191,.18)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block;color:#5eead4}.kpi span{color:#9fd8d2;font-size:13px;text-transform:uppercase;letter-spacing:.07em}
.row{display:flex;flex-wrap:wrap;gap:12px;justify-content:space-between;padding:14px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #2dd4bf}
.row.urg{border-color:#fb7185}.row p{margin:6px 0 0;color:#c9f2ec;line-height:1.5;flex-basis:100%}
.tag{background:rgba(45,212,191,.2);border-radius:999px;padding:3px 11px;font-size:13px;font-weight:700}
form{display:flex;flex-wrap:wrap;gap:14px;align-items:end}
label{display:flex;flex-direction:column;gap:6px;color:#9fd8d2;font-size:14px;font-weight:700}
input,select{border-radius:14px;border:1px solid rgba(255,255,255,.22);background:#04222a;color:#e6fbf7;padding:12px 14px;font-size:16px;min-width:140px}
.btn{border:0;border-radius:999px;padding:13px 24px;font-weight:800;background:linear-gradient(90deg,#2dd4bf,#22d3ee);color:#03252b;cursor:pointer}
.note{color:#8fc9c3;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1156</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2>
<div class="sea">
<svg class="waves" viewBox="0 0 1200 260" preserveAspectRatio="none" aria-hidden="true">
<path d="M0 90 Q 100 40 200 90 T 400 90 T 600 90 T 800 90 T 1000 90 T 1200 90 V260 H0 Z" fill="#0e7490" opacity=".55"/>
<path d="M0 140 Q 100 95 200 140 T 400 140 T 600 140 T 800 140 T 1000 140 T 1200 140 V260 H0 Z" fill="#2dd4bf" opacity=".38"/>
<path d="M0 195 Q 100 155 200 195 T 400 195 T 600 195 T 800 195 T 1000 195 T 1200 195 V260 H0 Z" fill="#5eead4" opacity=".30"/>
</svg>
<div class="buoys" id="buoys"></div></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="questions"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="urgent"></span><b id="k-urgent">–</b></div>
<div class="kpi"><span data-i18n="top"></span><b id="k-top">–</b></div>
<div class="kpi"><span data-i18n="themes"></span><b id="k-themes">–</b></div></div>
<h2 data-i18n="prioritylist"></h2><div id="list"></div></section>
<section class="card"><h2 data-i18n="try"></h2>
<form id="ask">
<label><span data-i18n="age"></span><input id="f-age" type="number" min="0" max="215" value="30" required></label>
<label><span data-i18n="theme"></span><select id="f-theme"></select></label>
<label><span data-i18n="urgency"></span><input id="f-urg" type="number" min="1" max="5" value="3" required></label>
<button class="btn" type="submit" data-i18n="add"></button></form>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N=__I18N__;
const THEMES=["sleep","food","play","school","safety","emotions"];
let lang=localStorage.getItem("ara1156-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, selTheme="sleep";
function t(k){return I18N[lang][k]||k;}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 document.getElementById("f-theme").innerHTML=THEMES.map(x=>'<option value="'+x+'"'+(x===selTheme?" selected":"")+'>'+t("theme_"+x)+'</option>').join("");
 if(data)render();}
function render(){const d=data;
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-urgent").textContent=d.urgent_count;
 document.getElementById("k-top").textContent=d.answers.length?t("theme_"+d.answers[0].tema):"–";
 document.getElementById("k-themes").textContent=Object.keys(d.by_theme).length;
 document.getElementById("buoys").innerHTML=THEMES.map(x=>{
   const n=(d.by_theme[x]||0);
   return '<button type="button" class="buoy'+(x===selTheme?" sel":"")+'" data-theme="'+x+'"><span class="ring">'+n+'</span><b>'+t("theme_"+x)+'</b><span>'+n+' · '+t("questions").toLowerCase()+'</span></button>';}).join("");
 document.querySelectorAll("[data-theme]").forEach(b=>b.onclick=()=>{selTheme=b.dataset.theme;apply();});
 document.getElementById("list").innerHTML=d.answers.map(a=>
  '<div class="row'+(a.urgente?" urg":"")+'"><strong>#'+a.prioridade+' · '+t("theme_"+a.tema)+'</strong>'+
  '<span class="tag">'+t("band_"+a.faixa)+' · '+a.idade_meses+' '+t("months")+'</span>'+
  '<span class="tag">'+t("urgencyword")+' '+a.urgencia+'/5</span>'+
  '<p>'+t(a.guidance_key)+'</p></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1156-lang",lang);apply();});
document.getElementById("ask").onsubmit=async e=>{e.preventDefault();
 selTheme=document.getElementById("f-theme").value;
 const q={idade_meses:+document.getElementById("f-age").value,tema:selTheme,urgencia:+document.getElementById("f-urg").value};
 try{const r=await fetch("/api/guide",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({perguntas:[q]})});
  if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=t("ok");}
 catch(err){document.getElementById("msg").textContent=t("err");}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>`
