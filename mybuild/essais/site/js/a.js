let n=+(localStorage.n||0)+1;localStorage.n=n;const d=await(await fetch("d.json")).json();document.querySelector("#t").textContent=d.t+" "+n;
