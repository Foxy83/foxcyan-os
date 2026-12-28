/* MyBlock. Moteur @ghostery/adblocker, MPL 2.0, https://github.com/ghostery/adblocker */
(()=>{var x={attribute:/\[\s*(?:(?<namespace>\*|[-\w]*)\|)?(?<name>[-\w\u{0080}-\u{FFFF}]+)\s*(?:(?<operator>\W?=)\s*(?<value>.+?)\s*(?<caseSensitive>[iIsS])?\s*)?\]/gu,id:/#(?<name>(?:[-\w\u{0080}-\u{FFFF}]|\\.)+)/gu,class:/\.(?<name>(?:[-\w\u{0080}-\u{FFFF}]|\\.)+)/gu,comma:/\s*,\s*/g,combinator:/\s*[\s>+~]\s*/g,"pseudo-element":/::(?<name>[-\w\u{0080}-\u{FFFF}]+)(?:\((?:¶*)\))?/gu,"pseudo-class":/:(?<name>[-\w\u{0080}-\u{FFFF}]+)(?:\((?<argument>¶*)\))?/gu,type:/(?:(?<namespace>\*|[-\w]*)\|)?(?<name>[-\w\u{0080}-\u{FFFF}]+)|\*/gu},X=new Set(["pseudo-class","pseudo-element"]),ae=new Set([...X,"attribute"]);var I=Object.assign({},x);I["pseudo-element"]=RegExp(x["pseudo-element"].source.replace("(?<argument>\xB6*)","(?<argument>.*?)"),"gu");I["pseudo-class"]=RegExp(x["pseudo-class"].source.replace("(?<argument>\xB6*)","(?<argument>.*)"),"gu");var v=new Set(["has-text","matches-path","matches-attr","matches-css","matches-css-after","matches-css-before","upward","xpath"]);var w;(function(t){t[t.Normal=0]="Normal",t[t.Extended=1]="Extended",t[t.Invalid=2]="Invalid"})(w||(w={}));var V=(function(){let t=[];return function(n){for(let[s,i]of t)if(n===s)return i;let r=document.createExpression(n);return t.push([n,r]),r}})();function H(t,e){try{if(typeof Node>"u"||typeof XPathResult>"u")return[];let n=V(e).evaluate(t,XPathResult.ORDERED_NODE_SNAPSHOT_TYPE);if(n.resultType!==XPathResult.ORDERED_NODE_SNAPSHOT_TYPE)return[];let r=[];for(let s=0;s<n.snapshotLength;s++){let i=n.snapshotItem(s);i?.nodeType===Node.ELEMENT_NODE&&r.push(i)}return r}catch{return[]}}function Q(t){let e=t.indexOf(":");if(e===-1)throw new Error("Invalid CSS value format: no colon found");let n=t.slice(0,e).trim(),r=t.slice(e+1).trim(),s=r.startsWith("/")&&r.lastIndexOf("/")>0;return{property:n,value:r,isRegex:s}}function O(t,e,n){let{property:r,value:s,isRegex:i}=Q(e),o=t.ownerDocument&&t.ownerDocument.defaultView;if(!o)throw new Error("No window context for element");let f=o.getComputedStyle(t,n)[r];return i?p(s).test(f):f===s}function p(t){if(t.startsWith("/")&&t.lastIndexOf("/")>0){let e=t.lastIndexOf("/"),n=t.slice(1,e),r=t.slice(e+1);if(r.length>3||!/^[imu]*$/.test(r))throw new Error(`Invalid regex flags: ${r}`);return new RegExp(n,r)}else return new RegExp(t)}function h(t){return t.startsWith('"')&&t.endsWith('"')||t.startsWith("'")&&t.endsWith("'")?t.slice(1,-1):t}function $(t,e){if(t=h(t),t.startsWith("/")&&(t.endsWith("/")||t.endsWith("/i"))){let n=!0;return t=t.slice(1),t.endsWith("/")?t=t.slice(0,-1):(t=t.slice(0,-2),n=!1),new RegExp(t,n===!1?"i":void 0).test(e)}return e.includes(t)}function y(t,e){if(e.type==="id"||e.type==="class"||e.type==="type"||e.type==="attribute")return t.matches(e.content);if(e.type==="list")return e.list.some(n=>y(t,n));if(e.type==="compound")return e.compound.every(n=>y(t,n));if(e.type==="pseudo-class"){if(e.name==="has")return e.subtree!==void 0&&l(t,e.subtree).length!==0;if(e.name==="not")return e.subtree!==void 0&&c(t,[e.subtree]).length===0;if(e.name==="has-text"){let{argument:n}=e;if(n===void 0)return!1;let r=t.textContent;return r===null?!1:$(n,r.trim())}else if(e.name==="min-text-length"){let n=Number(e.argument);if(Number.isNaN(n)||n<0)return!1;let r=t.textContent;return r===null?!1:r.length>=n}else if(e.name==="matches-path"){let{argument:n}=e;if(n===void 0)return!1;let r=t.ownerDocument?.defaultView;if(!r)return!1;let s=r.location.pathname,i=r.location.search,o=s+i;try{return p(n).test(o)}catch{return o.includes(n)}}else if(e.name==="matches-attr"){let{argument:n}=e;if(n===void 0)return!1;let r=n.indexOf("="),s,i;r===-1?s=n:(s=n.slice(0,r),i=n.slice(r+1)),s=h(s),i=i?h(i):void 0;let o=null;if(i?.startsWith("/")&&i.lastIndexOf("/")>0&&(o=p(i)),s.startsWith("/")&&s.lastIndexOf("/")>0){let u=p(s),f=[...t.attributes].filter(a=>u.test(a.name));return i?f.some(a=>o?o.test(a.value):a.value===i):f.length>0}else{let u=t.getAttribute(s);return u===null?!1:i?o?o.test(u):u===i:!0}}else{if(e.name==="matches-css")return e.argument!==void 0&&O(t,e.argument);if(e.name==="matches-css-after")return e.argument!==void 0&&O(t,e.argument,"::after");if(e.name==="matches-css-before")return e.argument!==void 0&&O(t,e.argument,"::before")}}return!1}function G(t,e){let n=e.left===void 0?[t]:l(t,e.left),r=e.right.type==="compound"?e.right.compound:[e.right],s=new Set;switch(e.combinator){case" ":for(let i of n)for(let o of i.querySelectorAll("*"))for(let u of c(o,r))s.add(u);break;case">":for(let i of n)for(let o of i.children)for(let u of c(o,r))s.add(u);break;case"~":for(let i of n){let o=i;for(;(o=o.nextElementSibling)!==null;)for(let u of c(o,r))s.add(u)}break;case"+":for(let i of n)if(i.nextElementSibling!==null)for(let o of c(i.nextElementSibling,r))s.add(o);break}return Array.from(s)}function K(t,e){if(e.type==="pseudo-class"){if(e.name==="upward"){if(e.argument===void 0)return[];let n=h(e.argument),r=t,s=Number(n);if(Number.isInteger(s)){if(s<=0||s>=256)return[];for(;(r=r.parentElement)!==null;)if(--s===0)return[r]}else for(;(r=r.parentElement)!==null;)if(r.matches(n))return[r];return[]}else if(e.name==="xpath")return e.argument===void 0?[]:H(t,e.argument)}return null}function c(t,e){if(e.length===0)return[];let n=[{element:t,index:0}],r=[];for(;n.length;){let s=n.pop(),{element:i}=s,{index:o}=s;for(;o<e.length;o++){let u=K(i,e[o]);if(u!==null){n.push(...u.map(a=>({element:a,index:o+1})));break}else if(y(i,e[o])===!1)break}o===e.length&&!r.includes(i)&&r.push(i)}return r}function R(t){return t.name==="xpath"||t.name==="upward"||t.name==="matches-path"}function d(t,e=!1){if(t.type==="id"||t.type==="class"||t.type==="type"||t.type==="attribute")return!1;if(t.type==="list"){for(let n of t.list)if(d(n,e))return!0;return!1}if(t.type==="compound"){for(let n of t.compound)if(d(n,e))return!0;return!1}return t.type==="complex"?d(t.right,e)?!0:!!(t.left!==void 0&&d(t.left,e)):t.type==="pseudo-class"?R(t)?!0:t.name==="has"?t.subtree===void 0?!1:e?!0:d(t.subtree,!0):v.has(t.name)||t.subtree!==void 0&&d(t.subtree,e):!1}function l(t,e){if(e.type==="id"||e.type==="class"||e.type==="type"||e.type==="attribute")return Array.from(t.querySelectorAll(e.content));if(e.type==="list"){let n=[];for(let r of e.list)for(let s of l(t,r))n.includes(s)||n.push(s);return n}if(e.type==="compound"){let n=[],[r,...s]=e.compound;for(let i of l(t,r))for(let o of c(i,s))n.includes(o)||n.push(o);return n}if(e.type==="complex")return G(t,e);if(e.type==="pseudo-class"){if(R(e))return c(t,[e]);if(!d(e))return Array.from(t.querySelectorAll(e.content));let n=[];for(let r of t.querySelectorAll("*"))for(let s of c(r,[e]))n.includes(s)||n.push(s);return n}return[]}function N(t,e){if(e.type==="pseudo-class"){if(e.name==="remove")t.remove();else if(e.name==="remove-attr"){if(e.argument===void 0)return;if(e.argument.startsWith("/")&&e.argument.endsWith("/")){let n=p(e.argument);for(let r=t.attributes.length-1;r>=0;r--){let s=t.attributes.item(r);s!==null&&n.test(s.name)&&t.removeAttribute(s.name)}}else return t.removeAttribute(h(e.argument))}else if(e.name==="remove-class"){if(e.argument===void 0)return;if(e.argument.startsWith("/")&&e.argument.endsWith("/")){let n=p(e.argument);for(let r=t.classList.length-1;r>=0;r--){let s=t.classList.item(r);s!==null&&n.test(s)&&t.classList.remove(s)}}else return t.classList.remove(h(e.argument))}}}var T="ghostery-adblocker-script",B=new Set(["br","head","link","meta","script","style","s"]);function Y(t,{waitFor:e,maxWait:n}){let r,s,i=()=>{clearTimeout(r),clearTimeout(s),r=void 0,s=void 0},o=()=>{i(),t()};return[()=>{n>0&&s===void 0&&(s=setTimeout(o,n)),clearTimeout(r),r=setTimeout(o,e)},i]}function F(t){return t.nodeType===1}function J(t){let e=[];for(let n of t)if(n.type==="attributes")F(n.target)&&e.push(n.target);else if(n.type==="childList")for(let r of n.addedNodes)F(r)&&r.id!==T&&e.push(r);return e}function Z(t=[document.documentElement]){let e=new Set(["br","head","link","meta","script","style","s"]),n=new Set,r=new Set,s=new Set,i=new Set;for(let o of t)for(let u of[o,...o.querySelectorAll("[id]:not(html):not(body),[class]:not(html):not(body),[href]:not(html):not(body)")]){if(i.has(u)||(i.add(u),e.has(u.nodeName.toLowerCase())))continue;let f=u.getAttribute("id");typeof f=="string"&&s.add(f);let a=u.classList;for(let q of a)n.add(q);let C=u.getAttribute("href");typeof C=="string"&&r.add(C)}return{classes:Array.from(n),hrefs:Array.from(r),ids:Array.from(s)}}var b=class{constructor(e){this.cb=e,this.knownIds=new Set,this.knownHrefs=new Set,this.knownClasses=new Set,this.observer=null}queryAll(e){this.cb({type:"elements",elements:[e.document.documentElement]}),this.handleUpdatedNodes([e.document.documentElement])}start(e){if(this.observer===null&&e.MutationObserver!==void 0){let n=new Set,r=()=>{this.handleUpdatedNodes(Array.from(n)),n.clear()},[s,i]=Y(r,{waitFor:25,maxWait:1e3});this.observer=new e.MutationObserver(o=>{J(o).forEach(n.add,n),n.size>512?(i(),r()):s()}),this.observer.observe(e.document.documentElement,{attributes:!0,attributeFilter:["class","id","href"],childList:!0,subtree:!0})}}stop(){this.observer!==null&&(this.observer.disconnect(),this.observer=null)}handleNewFeatures({hrefs:e,ids:n,classes:r}){let s=[],i=[],o=[];for(let u of n)this.knownIds.has(u)===!1&&(s.push(u),this.knownIds.add(u));for(let u of r)this.knownClasses.has(u)===!1&&(i.push(u),this.knownClasses.add(u));for(let u of e)this.knownHrefs.has(u)===!1&&(o.push(u),this.knownHrefs.add(u));return s.length!==0||i.length!==0||o.length!==0?(this.cb({type:"features",classes:i,hrefs:o,ids:s}),!0):!1}handleUpdatedNodes(e){return e.length!==0?(this.cb({type:"elements",elements:e.filter(n=>B.has(n.nodeName.toLowerCase())===!1)}),this.handleNewFeatures(Z(e))):!1}};function P(t){return`try{${t}}catch(c){}!function(){var c=document.currentScript,e=c&&c.parentNode;e&&e.removeChild(c)}();`}function _(t,e){let n=e.head||e.documentElement||e;n!==null&&n.appendChild(t)}function ee(t,e){let n=e.createElement("script");n.type="text/javascript",n.id=T,n.async=!1,n.appendChild(e.createTextNode(P(t))),_(n,e)}function te(t){try{return t.defaultView?.navigator?.userAgent?.indexOf("Firefox")!==-1}catch{return!1}}async function ne(t,e){let n=e.defaultView,r=e.createElement("script");r.async=!1,r.id=T;let s=new n.Blob([P(t)],{type:"text/javascript; charset=utf-8"}),i=n.URL.createObjectURL(s);r.src=await i,_(r,e),n.URL.revokeObjectURL(i)}function k(t,e){te(e)?ne(t,e):ee(t,e)}var D=!0,g=null,A=null,m=new Set,S=new Map,E=new Map;function W(){g!==null&&(g.stop(),g=null)}function re(t){return new Promise(e=>{chrome.runtime.sendMessage({action:"getCosmeticsFilters",...t},n=>{n!==void 0&&e(n)})})}function L(t,e,n){let r=n.get(t)?.get(e);if(r!==void 0)return r;let s=new Set(l(t,e.ast));if(e.attribute!==void 0){let i=n.get(t);i===void 0&&(i=new Map,n.set(t,i));let o=i.get(e);o===void 0&&(o=new Set,i.set(e,o));for(let u of s)o.add(u)}return s}function se(){if(m.size===0||S.size===0)return;let t=new Map,e=new Map,n=[...m].filter(r=>r.isConnected===!0);m.clear();for(let r of n)for(let s of S.values())for(let i of L(r,s,t))s.directive!==void 0?N(i,s.directive):s.attribute!==void 0&&E.has(i)===!1&&e.set(i,{selector:s,root:r});for(let[r,{selector:s,root:i}]of e.entries())s.attribute!==void 0&&(r.setAttribute(s.attribute,""),E.set(r,{selector:s,root:i}));for(let[r,{selector:s,root:i}]of[...E.entries()])s.attribute!==void 0&&(i.isConnected===!1||r.isConnected===!1||L(i,s,t).has(r)===!1)&&(E.delete(r),r.removeAttribute(s.attribute))}function M(t){if(S.size!==0&&!m.has(window.document.documentElement)){for(let e of t){if(e===window.document.documentElement){m.clear(),m.add(e);break}m.add(e)}A===null&&(A=setTimeout(()=>{A=null,se()},1e3))}}function U(t,{active:e,scripts:n,extended:r}){if(e===!1){D=!1,W();return}else D=!0;if(n)for(let s of n)try{k(s,t.document)}catch{}if(r&&r.length>0){for(let s of r)S.set(s.id,s);M([t.document.documentElement])}}function j(t,e=!0,n=re){n({lifecycle:"start",ids:[],classes:[],hrefs:[]}).then(r=>U(t,r)),t.addEventListener("DOMContentLoaded",()=>{g=new b(r=>{r.type==="elements"?r.elements.length!==0&&M(r.elements):n({...r,lifecycle:"dom-update"}).then(s=>U(t,s))}),g.queryAll(t),D&&e&&g.start(t)},{once:!0,passive:!0}),t.addEventListener("pagehide",W,{once:!0,passive:!0})}j(window,!0);})();

/* MyBlock — règles perso + outil interactif « Bloquer l'élément » (façon AdBlock) */
(function(){
  if (window !== window.top) return;
  const STYLE_ID = 'myadblock-perso-css';
  function applyRules(list) {
    let st = document.getElementById(STYLE_ID);
    const valid = (list || []).filter(s => typeof s === 'string' && s.trim());
    if (!valid.length) { if (st) st.remove(); return; }
    if (!st) {
      st = document.createElement('style');
      st.id = STYLE_ID;
      (document.head || document.documentElement).appendChild(st);
    }
    st.textContent = valid.map(s => s + ' { display: none !important; visibility: hidden !important; }').join('\n');
  }
  try {
    chrome.runtime.sendMessage({ a: 'regles', url: location.href }, r => { if (r && r.regles) applyRules(r.regles); });
  } catch {}

  let active = false, box = null, tip = null, panel = null, curEl = null, locked = false, previewSt = null;

  function cssEscape(s) {
    return typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(s) : s.replace(/([^\w-])/g, '\\$1');
  }
  function buildSelector(el) {
    if (!el || el === document.body || el === document.documentElement) return '';
    if (el.id && !/^\d/.test(el.id) && el.id.length < 60) {
      const idSel = '#' + cssEscape(el.id);
      try { if (document.querySelectorAll(idSel).length === 1) return idSel; } catch {}
    }
    const parts = [];
    let node = el, depth = 0;
    while (node && node.nodeType === 1 && node !== document.body && depth < 4) {
      let p = node.tagName.toLowerCase();
      if (node.id && !/^\d/.test(node.id) && node.id.length < 60) {
        parts.unshift('#' + cssEscape(node.id));
        break;
      }
      const cls = Array.from(node.classList || []).filter(c => c.length < 40 && !/^(hover|active|focus|open|selected)$/i.test(c)).slice(0, 2);
      if (cls.length) p += '.' + cls.map(cssEscape).join('.');
      else if (node.parentElement) {
        const sibs = Array.from(node.parentElement.children).filter(x => x.tagName === node.tagName);
        if (sibs.length > 1) p += ':nth-of-type(' + (sibs.indexOf(node) + 1) + ')';
      }
      parts.unshift(p);
      const joined = parts.join(' > ');
      try { if (document.querySelectorAll(joined).length <= 3) break; } catch {}
      node = node.parentElement;
      depth++;
    }
    return parts.join(' > ');
  }

  function highlight(el) {
    if (!box || !el || el === document.documentElement || el === document.body) {
      if (box) box.style.display = 'none';
      if (tip) tip.style.display = 'none';
      return;
    }
    const r = el.getBoundingClientRect();
    box.style.display = 'block';
    box.style.left = r.left + 'px';
    box.style.top = r.top + 'px';
    box.style.width = Math.max(0, r.width) + 'px';
    box.style.height = Math.max(0, r.height) + 'px';
    tip.style.display = 'block';
    const label = el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') + (el.classList.length ? '.' + Array.from(el.classList).slice(0, 2).join('.') : '') + ' (' + Math.round(r.width) + '×' + Math.round(r.height) + ')';
    tip.textContent = label;
    tip.style.left = Math.max(6, Math.min(window.innerWidth - 260, r.left)) + 'px';
    tip.style.top = (r.top > 30 ? r.top - 26 : r.bottom + 6) + 'px';
  }

  function stopPicker() {
    active = false; locked = false; curEl = null;
    if (box) { box.remove(); box = null; }
    if (tip) { tip.remove(); tip = null; }
    if (panel) { panel.remove(); panel = null; }
    if (previewSt) { previewSt.remove(); previewSt = null; }
    document.removeEventListener('mousemove', onMove, true);
    document.removeEventListener('click', onClick, true);
    document.removeEventListener('keydown', onKey, true);
    document.removeEventListener('wheel', onWheel, true);
  }

  function isUi(el) {
    return el && el.closest && !!el.closest('#myadblock-picker-panel,#myadblock-picker-box,#myadblock-picker-tip');
  }
  function onMove(e) {
    if (!active || locked) return;
    const el = document.elementFromPoint(e.clientX, e.clientY);
    if (!el || isUi(el)) return;
    curEl = el;
    highlight(el);
  }
  function onWheel(e) {
    if (!active || !curEl) return;
    if (isUi(e.target)) return;
    e.preventDefault();
    if (e.deltaY < 0 && curEl.parentElement && curEl.parentElement !== document.body) {
      curEl = curEl.parentElement; highlight(curEl); if (locked) updatePanelSel();
    } else if (e.deltaY > 0 && curEl.firstElementChild) {
      curEl = curEl.firstElementChild; highlight(curEl); if (locked) updatePanelSel();
    }
  }
  function onKey(e) {
    if (!active) return;
    if (e.key === 'Escape') { e.preventDefault(); stopPicker(); }
  }
  function onClick(e) {
    if (!active || isUi(e.target)) return;
    e.preventDefault();
    e.stopPropagation();
    const el = document.elementFromPoint(e.clientX, e.clientY);
    if (!el || isUi(el)) return;
    curEl = el;
    locked = true;
    highlight(el);
    openPanel();
  }

  function updatePanelSel() {
    if (!panel || !curEl) return;
    const inp = panel.querySelector('input');
    inp.value = buildSelector(curEl);
    refreshMatchCount(inp.value);
  }
  function refreshMatchCount(sel) {
    if (!panel) return;
    const cnt = panel.querySelector('.mab-cnt');
    try {
      const n = sel.trim() ? document.querySelectorAll(sel).length : 0;
      cnt.textContent = n + (n > 1 ? ' éléments correspondants' : ' élément correspondant');
      cnt.style.color = n > 0 ? '#00e5ff' : '#ff6b81';
    } catch {
      cnt.textContent = 'Sélecteur CSS invalide';
      cnt.style.color = '#ff6b81';
    }
    if (previewSt) {
      try { previewSt.textContent = sel.trim() ? sel + ' { opacity: 0.12 !important; outline: 2px dashed #ff5c72 !important; }' : ''; } catch {}
    }
  }

  function openPanel() {
    if (panel) { updatePanelSel(); return; }
    panel = document.createElement('div');
    panel.id = 'myadblock-picker-panel';
    panel.style.cssText = 'position:fixed;right:18px;bottom:18px;z-index:2147483647;width:360px;max-width:calc(100vw - 36px);background:#061319;color:#e9f8fb;border:1px solid #00e5ff;border-radius:14px;padding:14px;box-shadow:0 16px 40px rgba(0,0,0,.65);font:13px/1.4 Roboto,"Segoe UI",system-ui,sans-serif;display:grid;gap:9px';
    const title = document.createElement('div');
    title.style.cssText = 'display:flex;justify-content:space-between;align-items:center;font-weight:700;font-size:14px;color:#00e5ff';
    title.textContent = 'MyBlock — Bloquer cet élément';
    const inp = document.createElement('input');
    inp.type = 'text';
    inp.style.cssText = 'width:100%;padding:7px 9px;border-radius:8px;border:1px solid #1f4b5c;background:#0b2029;color:#e9f8fb;font:12px monospace';
    const cnt = document.createElement('div');
    cnt.className = 'mab-cnt';
    cnt.style.cssText = 'font-size:12px;color:#9dbac2';
    const row1 = document.createElement('div');
    row1.style.cssText = 'display:flex;gap:6px';
    const mk = (txt, bg, fg, fn) => {
      const b = document.createElement('button');
      b.type = 'button';
      b.textContent = txt;
      b.style.cssText = 'flex:1;padding:7px 10px;border:0;border-radius:8px;cursor:pointer;font:600 12.5px inherit;background:' + bg + ';color:' + fg;
      b.onclick = fn;
      return b;
    };
    const bPar = mk('↑ Élément parent', '#102b36', '#d6f3f8', () => {
      if (curEl && curEl.parentElement && curEl.parentElement !== document.body) {
        curEl = curEl.parentElement; highlight(curEl); updatePanelSel();
      }
    });
    const bPrev = mk('Aperçu', '#102b36', '#d6f3f8', () => {
      if (previewSt) { previewSt.remove(); previewSt = null; bPrev.textContent = 'Aperçu'; }
      else {
        previewSt = document.createElement('style');
        (document.head || document.documentElement).appendChild(previewSt);
        bPrev.textContent = 'Arrêter aperçu';
        refreshMatchCount(inp.value);
      }
    });
    row1.append(bPar, bPrev);
    const row2 = document.createElement('div');
    row2.style.cssText = 'display:flex;gap:6px';
    const bOk = mk('Bloquer', '#00e5ff', '#02161b', () => {
      const sel = inp.value.trim();
      if (!sel) return;
      try { document.querySelectorAll(sel); } catch { return; }
      chrome.runtime.sendMessage({ a: 'ajoutRegle', sel }, r => { if (r && r.regles) applyRules(r.regles); });
      stopPicker();
    });
    const bNo = mk('Annuler', '#1b2e38', '#9dbac2', stopPicker);
    row2.append(bOk, bNo);
    inp.oninput = () => refreshMatchCount(inp.value);
    panel.append(title, inp, cnt, row1, row2);
    document.documentElement.appendChild(panel);
    updatePanelSel();
  }

  function startPicker() {
    if (active) stopPicker();
    active = true; locked = false;
    box = document.createElement('div');
    box.id = 'myadblock-picker-box';
    box.style.cssText = 'position:fixed;pointer-events:none;z-index:2147483646;border:2px solid #00e5ff;background:rgba(0,229,255,.16);border-radius:4px;display:none;box-shadow:0 0 12px rgba(0,229,255,.45)';
    tip = document.createElement('div');
    tip.id = 'myadblock-picker-tip';
    tip.style.cssText = 'position:fixed;pointer-events:none;z-index:2147483647;background:#061319;color:#00e5ff;border:1px solid #00e5ff;border-radius:6px;padding:2px 7px;font:600 11.5px monospace;display:none;white-space:nowrap;max-width:280px;overflow:hidden;text-overflow:ellipsis';
    document.documentElement.append(box, tip);
    document.addEventListener('mousemove', onMove, true);
    document.addEventListener('click', onClick, true);
    document.addEventListener('keydown', onKey, true);
    document.addEventListener('wheel', onWheel, { capture: true, passive: false });
  }

  chrome.runtime.onMessage.addListener(m => {
    if (!m) return;
    if (m.a === 'picker') startPicker();
    else if (m.a === 'majRegles') applyRules(m.regles || []);
  });
})();
