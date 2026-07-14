package main

// pageHTML is the self-contained reader. /*__DATA__*/ is replaced with the
// canon JSON at build time. No external fonts, scripts, or styles — one file,
// works offline forever. JS avoids backticks so this Go raw literal stays clean.
const pageHTML = `<!doctype html>
<html lang="gez-Latn">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>The Ethiopian Tewahedo Scriptures</title>
<style>
:root{
  --bg:#faf7f0; --panel:#f3ede0; --ink:#2b2620; --soft:#6b6250; --line:#e0d7c4;
  --accent:#8a6d3b; --accent2:#b08d57; --hi:#fff3c4; --shadow:0 1px 3px rgba(0,0,0,.08);
}
@media (prefers-color-scheme:dark){:root{
  --bg:#17140f; --panel:#211d16; --ink:#ece5d6; --soft:#9c927e; --line:#332c20;
  --accent:#c9a86a; --accent2:#a9884f; --hi:#4a3c18; --shadow:0 1px 3px rgba(0,0,0,.4);
}}
:root[data-theme=light]{
  --bg:#faf7f0; --panel:#f3ede0; --ink:#2b2620; --soft:#6b6250; --line:#e0d7c4;
  --accent:#8a6d3b; --accent2:#b08d57; --hi:#fff3c4; --shadow:0 1px 3px rgba(0,0,0,.08);
}
:root[data-theme=dark]{
  --bg:#17140f; --panel:#211d16; --ink:#ece5d6; --soft:#9c927e; --line:#332c20;
  --accent:#c9a86a; --accent2:#a9884f; --hi:#4a3c18; --shadow:0 1px 3px rgba(0,0,0,.4);
}
*{box-sizing:border-box}
html,body{margin:0;height:100%}
body{background:var(--bg);color:var(--ink);
  font-family:"Iowan Old Style","Palatino Linotype",Palatino,Georgia,"Times New Roman",serif;
  -webkit-text-size-adjust:100%}
header{position:sticky;top:0;z-index:20;background:var(--panel);border-bottom:1px solid var(--line);
  box-shadow:var(--shadow);padding:env(safe-area-inset-top) 0 0}
.bar{display:flex;align-items:center;gap:.6rem;padding:.55rem .8rem;max-width:1100px;margin:0 auto}
.bar h1{font-size:1rem;font-weight:600;margin:0;letter-spacing:.02em;flex:1;white-space:nowrap;
  overflow:hidden;text-overflow:ellipsis;color:var(--accent)}
button{font:inherit;color:var(--ink);background:transparent;border:1px solid var(--line);
  border-radius:.5rem;padding:.35rem .6rem;cursor:pointer;line-height:1}
button:hover{border-color:var(--accent2)}
button.icon{border:none;font-size:1.15rem;padding:.3rem .45rem}
#search{flex:1;min-width:0;font:inherit;color:var(--ink);background:var(--bg);
  border:1px solid var(--line);border-radius:.5rem;padding:.4rem .6rem}
#search:focus{outline:none;border-color:var(--accent2)}
.wrap{max-width:1100px;margin:0 auto;display:flex}
nav{width:280px;flex:none;border-right:1px solid var(--line);height:calc(100vh - 52px);
  overflow:auto;padding:.5rem 0 3rem;background:var(--panel)}
nav .sec{font-size:.72rem;letter-spacing:.09em;text-transform:uppercase;color:var(--soft);
  padding:.8rem 1rem .25rem;font-weight:700}
nav a{display:block;padding:.32rem 1rem;color:var(--ink);text-decoration:none;font-size:.95rem;cursor:pointer}
nav a:hover{background:var(--bg)}
nav a.active{color:var(--accent);font-weight:700;box-shadow:inset 3px 0 var(--accent)}
main{flex:1;min-width:0;height:calc(100vh - 52px);overflow:auto;padding:1.2rem 1.4rem 6rem}
.reader{max-width:44rem;margin:0 auto}
.bktitle{font-size:1.9rem;color:var(--accent);margin:.2rem 0 .1rem;font-weight:700}
.section-tag{color:var(--soft);font-size:.8rem;letter-spacing:.08em;text-transform:uppercase;margin-bottom:1rem}
.chapnav{display:flex;align-items:center;gap:.5rem;flex-wrap:wrap;margin:.4rem 0 1.3rem}
.chapnav select{font:inherit;color:var(--ink);background:var(--panel);border:1px solid var(--line);
  border-radius:.5rem;padding:.35rem .5rem}
.chapno{font-size:.8rem;color:var(--soft);letter-spacing:.06em}
.verses{font-size:1.16rem;line-height:1.95}
.v{display:inline}
.vn{font-size:.68em;color:var(--accent2);font-weight:700;vertical-align:.35em;margin:0 .28em 0 .1em;
  font-family:ui-sans-serif,system-ui,sans-serif;user-select:none}
.v.hit{background:var(--hi);border-radius:.2rem;box-shadow:0 0 0 .18em var(--hi)}
.foot{display:flex;justify-content:space-between;margin:2.4rem 0 0;gap:1rem}
.results{max-width:44rem;margin:0 auto}
.results .rc{color:var(--soft);font-size:.85rem;margin:.2rem 0 1rem}
.res{display:block;padding:.6rem .2rem;border-bottom:1px solid var(--line);cursor:pointer;text-decoration:none;color:inherit}
.res:hover{background:var(--panel)}
.res .r{color:var(--accent);font-weight:700;font-size:.85rem;font-family:ui-sans-serif,system-ui,sans-serif}
.res .t{color:var(--ink);font-size:1rem;line-height:1.6}
.res mark{background:var(--hi);color:inherit;border-radius:.15rem;padding:0 .05em}
.scrim{display:none;position:fixed;inset:52px 0 0;background:rgba(0,0,0,.4);z-index:15}
#menu{display:none}
.tradition{color:var(--soft);font-size:.82rem;line-height:1.5;margin:2rem 0 0;padding-top:1rem;border-top:1px solid var(--line)}
@media (max-width:760px){
  nav{position:fixed;left:0;top:52px;bottom:0;z-index:16;transform:translateX(-100%);
    transition:transform .2s ease;box-shadow:var(--shadow);width:82%}
  body.nav-open nav{transform:none}
  body.nav-open .scrim{display:block}
  #menu{display:inline-flex}
  main{height:calc(100vh - 52px)}
  .bktitle{font-size:1.55rem}
  .verses{font-size:1.12rem}
}
</style>
</head>
<body>
<header>
  <div class="bar">
    <button id="menu" class="icon" aria-label="Books">&#9776;</button>
    <h1 id="title">Ethiopian Tewahedo Scriptures</h1>
    <input id="search" type="search" placeholder="Search the Word&hellip;" autocomplete="off" spellcheck="false">
    <button id="theme" class="icon" aria-label="Theme">&#9788;</button>
  </div>
</header>
<div class="scrim" id="scrim"></div>
<div class="wrap">
  <nav id="nav" aria-label="Books"></nav>
  <main id="main"><div class="reader" id="reader"></div></main>
</div>
<script id="db" type="application/json">/*__DATA__*/</script>
<script>
(function(){
"use strict";
var DB = JSON.parse(document.getElementById("db").textContent);
var BOOKS = DB.books;
var bySlug = {}; BOOKS.forEach(function(b){ bySlug[b.slug]=b; });
var LS = "etw-reader";
var state = load() || { slug: BOOKS[0].slug, ch: 0 };
var el = function(id){ return document.getElementById(id); };

function load(){ try{ return JSON.parse(localStorage.getItem(LS)); }catch(e){ return null; } }
function save(){ try{ localStorage.setItem(LS, JSON.stringify(state)); }catch(e){} }

// theme
var theme = (function(){ try{ return localStorage.getItem("etw-theme"); }catch(e){ return null; } })();
if(theme) document.documentElement.setAttribute("data-theme", theme);
el("theme").onclick = function(){
  var cur = document.documentElement.getAttribute("data-theme");
  var mqDark = window.matchMedia("(prefers-color-scheme:dark)").matches;
  var next = cur ? (cur==="dark"?"light":"dark") : (mqDark?"light":"dark");
  document.documentElement.setAttribute("data-theme", next);
  try{ localStorage.setItem("etw-theme", next); }catch(e){}
};

// nav
function buildNav(){
  var nav = el("nav"), html = "", lastSec = "";
  BOOKS.forEach(function(b){
    if(b.section !== lastSec){ html += '<div class="sec">'+esc(b.section)+'</div>'; lastSec=b.section; }
    html += '<a data-slug="'+b.slug+'">'+esc(b.title)+'</a>';
  });
  nav.innerHTML = html;
  nav.onclick = function(e){
    var a = e.target.closest("a[data-slug]"); if(!a) return;
    openBook(a.getAttribute("data-slug"), 0); closeNav();
  };
}
function markNav(){
  var links = el("nav").querySelectorAll("a[data-slug]");
  links.forEach(function(a){ a.classList.toggle("active", a.getAttribute("data-slug")===state.slug); });
  var act = el("nav").querySelector("a.active"); if(act) act.scrollIntoView({block:"nearest"});
}

// reader
function openBook(slug, ch, hitVerse){
  var b = bySlug[slug]; if(!b) return;
  if(ch<0) ch=0; if(ch>=b.chapters.length) ch=b.chapters.length-1;
  state.slug=slug; state.ch=ch; save();
  renderChapter(b, ch, hitVerse); markNav();
  el("main").scrollTop = 0;
}
function renderChapter(b, ch, hitVerse){
  var verses = b.chapters[ch] || [];
  var h = '<div class="bktitle">'+esc(b.title)+'</div>';
  h += '<div class="section-tag">'+esc(b.section)+'</div>';
  h += chapPicker(b, ch);
  h += '<div class="verses">';
  verses.forEach(function(t, i){
    if(!t) return;
    var cls = (hitVerse===i+1) ? "v hit" : "v";
    h += '<span class="'+cls+'" id="v'+(i+1)+'"><span class="vn">'+(i+1)+'</span>'+esc(t)+'</span> ';
  });
  h += '</div>';
  h += '<div class="foot">'+
       (ch>0 ? '<button data-go="'+(ch-1)+'">&#8592; Chapter '+ch+'</button>' : '<span></span>')+
       (ch<b.chapters.length-1 ? '<button data-go="'+(ch+1)+'">Chapter '+(ch+2)+' &#8594;</button>' : '<span></span>')+
       '</div>';
  h += '<div class="tradition">'+esc(DB.tradition||"")+'<br>Transliteration from the Ge&#699;ez manuscript corpus (IAM — Divine Word Restoration). Ge&#699;ez script &amp; English rendering in progress.</div>';
  el("reader").innerHTML = h;
  el("title").textContent = b.title + " " + (ch+1);
  el("reader").querySelector(".chapnav select").onchange = function(){ openBook(b.slug, +this.value); };
  el("reader").querySelectorAll("button[data-go]").forEach(function(btn){
    btn.onclick = function(){ openBook(b.slug, +btn.getAttribute("data-go")); };
  });
  if(hitVerse){ var v=el("v"+hitVerse); if(v) v.scrollIntoView({block:"center"}); }
}
function chapPicker(b, ch){
  var opts=""; for(var i=0;i<b.chapters.length;i++){ opts+='<option value="'+i+'"'+(i===ch?" selected":"")+'>Chapter '+(i+1)+'</option>'; }
  return '<div class="chapnav"><select>'+opts+'</select><span class="chapno">'+b.chapters.length+' chapters</span></div>';
}

// search
var searchTimer;
el("search").addEventListener("input", function(){
  clearTimeout(searchTimer);
  var q = this.value.trim();
  searchTimer = setTimeout(function(){ q ? runSearch(q) : openBook(state.slug, state.ch); }, 160);
});
function runSearch(q){
  var needle = q.toLowerCase(), hits=[], cap=300;
  for(var bi=0; bi<BOOKS.length && hits.length<cap; bi++){
    var b=BOOKS[bi];
    for(var c=0;c<b.chapters.length && hits.length<cap;c++){
      var vs=b.chapters[c];
      for(var v=0;v<vs.length;v++){
        if(vs[v] && vs[v].toLowerCase().indexOf(needle)>=0){
          hits.push({b:b,c:c,v:v+1,t:vs[v]});
          if(hits.length>=cap) break;
        }
      }
    }
  }
  var h='<div class="rc">'+hits.length+(hits.length>=cap?"+":"")+' verse'+(hits.length===1?"":"s")+' &middot; &ldquo;'+esc(q)+'&rdquo;</div>';
  hits.forEach(function(hit){
    h+='<a class="res" data-slug="'+hit.b.slug+'" data-c="'+hit.c+'" data-v="'+hit.v+'">'+
       '<span class="r">'+esc(hit.b.title)+' '+(hit.c+1)+':'+hit.v+'</span><br>'+
       '<span class="t">'+highlight(hit.t, needle)+'</span></a>';
  });
  if(!hits.length) h+='<p style="color:var(--soft)">No verses found.</p>';
  var r=el("reader"); r.className="results"; r.innerHTML=h;
  el("title").textContent='Search';
  r.onclick=function(e){
    var a=e.target.closest("a.res"); if(!a) return; e.preventDefault();
    el("reader").className="reader";
    openBook(a.getAttribute("data-slug"), +a.getAttribute("data-c"), +a.getAttribute("data-v"));
    el("search").value="";
  };
}
function highlight(t, needle){
  var lo=t.toLowerCase(), i=lo.indexOf(needle); if(i<0) return esc(t);
  var start=Math.max(0,i-40), pre=(start>0?"…":"");
  return pre+esc(t.slice(start,i))+'<mark>'+esc(t.slice(i,i+needle.length))+'</mark>'+esc(t.slice(i+needle.length,i+needle.length+120))+(t.length>i+needle.length+120?"…":"");
}

function esc(s){ return String(s).replace(/[&<>"]/g,function(c){return{"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c];}); }

// mobile nav
el("menu").onclick=function(){ document.body.classList.toggle("nav-open"); };
el("scrim").onclick=closeNav;
function closeNav(){ document.body.classList.remove("nav-open"); }

buildNav();
openBook(state.slug, state.ch);
})();
</script>
</body>
</html>`
