      /* Craft consumable */
      let craftList = null;
      function craftFill() {
        $("#cr-item").innerHTML = (craftList || [])
          .filter((r) => r.kind == $("#cr-kind").value && (view !== "plan" || r.ench === +$("#p-ench").value))
          .sort((a, b) => a.tier - b.tier || a.id.localeCompare(b.id))
          .map((r) => `<option value="${esc(r.id)}">T${r.tier}.${r.ench} ${esc(r.name || r.id)}</option>`)
          .join("");
      }
      let craftCache = { key: "", at: 0, data: null };
      async function craftAll() {
        if (view === "chk") {
          const d = await api("/api/checklist?craft=" + $("#cr-kind").value + "&ench=" + +$("#k-ench").value);
          d.craft = true;
          return chkHTML(d);
        }
        const kind = $("#cr-kind").value;
        const src = view === "chk" ? "history" : view === "trip" ? crSrc("#t-src") : "history";
        const days = view === "stab" ? +$("#s-days").value + (+$("#s-hold").value || 0) : view === "trip" ? +$("#t-avg").value || 0 : 0;
        const url = "/api/craft?id=all&kind=" + kind + "&src=" + src + "&days=" + Math.min(30, Math.ceil(days)) + (view === "trip" ? crQ(1) + "&" + new URLSearchParams({
          cap: Math.max(0, +$("#t-mount").value + +$("#t-base").value - $("#t-gear").value), fee: crOpts().fee,
          from: $("#t-from").value, to: $("#t-to").value, avg: +$("#t-avg").value || 0, tdays: +$("#t-days").value || 0, share: +$("#t-share").value || 0 }) : "");
        if (craftCache.key !== url || Date.now() - craftCache.at > 10000)
          craftCache = { key: url, at: Date.now(), data: await api(url) };
        if (view === "trip") return craftTrip(craftCache.data);
        if (view === "stab") return craftStab(craftCache.data);
        if (view === "calc") {
          const n = Math.max(1, Math.floor(+$("#c-qty").value || 1));
          const srcs = $("#c-src").value === "both" ? ["orders", "history"] : [crSrc("#c-src")];
          const list = await Promise.all(srcs.map(async (x) => ({
            tag: srcs.length > 1 ? (x === "orders" ? "order" : "history") : "",
            d: await api("/api/craft?id=all&kind=" + kind + "&src=" + x + crQ(n)),
          })));
          return craftTable(list, n);
        }

      }
      const crName = (r) => `T${r.tier}.${r.ench} ${esc(r.name || r.id)}`;
      function craftTable(list, n) {
        const { rrr, fee, tax, safe, margin } = crOpts();
        const ench = +$("#c-ench").value, gather = $("#c-gather").value === "1";
        const num = (v) => fmt(Math.round(v));
        const byId = new Map();
        let total = 0;
        for (const { tag, d } of list) {
          total = d.recipes.filter((r) => r.ench === ench).length;
          for (const r of d.recipes) {
            if (r.ench !== ench) continue;
            const Q = d.quotes[r.id];
            const fixed = n * (fee + r.silver);
            let matCost = 0, full = true, short = false;
            const mats = r.mats.map((m) => {
              const q = (gather ? Q.mats : Q.buy)[m.id];
              const need = Math.ceil(n * m.n * (m.ret ? 1 - rrr : 1));
              if (!q) full = false;
              else {
                matCost += need * q.price * (gather ? 1 - tax : 1);
                short = short || q.short > 0;
              }
              return { m, q, need };
            });
            const sell = Q.sell.filter((q) => !(safe && q.city === "Caerleon")).sort((a, b) => b.price - a.price)[0];
            if (!full || !sell || fixed + matCost <= 0) continue;
            const rev = n * r.out * sell.price * (1 - tax);
            const gain = rev - fixed - matCost;
            const vol = (d.prices[r.id].find((p) => p.city === sell.city) || {}).vol24;
            const row = { r, tag, mats, sell, vol, rev, fixed, matCost, gain, short: short || sell.short > 0, margin: (100 * gain) / (fixed + matCost) };
            if (!byId.has(r.id)) byId.set(r.id, []);
            byId.get(r.id).push(row);
          }
        }
        // one group per item (order line first), best margin first
        const groups = [...byId.values()].sort((a, b) => b[0].margin - a[0].margin);
        const detail = (x) => {
          const lines = x.mats.map(({ m, q, need }) => {
            // the highest buy price (or lowest sale value) at which the profit is zero
            const limit = x.matCost > 0 ? (q.price * (x.rev - x.fixed)) / x.matCost : 0;
            return `<tr><td>${esc(m.name || m.id)}</td><td>${num(need)}</td><td>${num(q.price)} <span class="sub">${esc(q.city)}${q.avg ? " (history)" : ""}</span>${q.short ? ` <span class="w">stok order kurang ${num(q.short)}</span>` : ""}</td><td>${limit > 0 ? (gather ? "" : "≤ ") + num(limit) : "-"}</td><td>${num(need * q.price)}</td></tr>`;
          }).join("");
          return `<table><tr><th>Bahan</th><th>Butuh (bersih)</th><th>${gather ? "Harga jual bahan" : "Harga beli"}</th><th>Harga impas</th><th>Nilai</th></tr>${lines}</table><div class="meta">Hasil ${num(n * x.r.out)} item, dijual di ${esc(x.sell.city)} ${num(x.sell.price)}. Bersih ${num(x.rev)} − station ${num(x.fixed)} − ${gather ? "nilai bahan jika dijual" : "belanja"} ${num(x.matCost)} = ${num(x.gain)}. Return rate ${(rrr * 100).toFixed(1)}%.</div>`;
        };
        const body = groups.flat().map((x) => {
          const key = "cr-" + x.r.id + "-" + x.tag;
          return `<tr class="data ${x.margin >= margin ? "hit" : ""}" data-key="${esc(key)}"><td>${crName(x.r)}${x.tag ? `<small class="${x.tag === "history" ? "stale" : "pos"}" style="display:block">${x.tag}</small>` : ""}</td><td>${num(x.fixed + x.matCost)}</td><td class="${x.gain > 0 ? "pos" : "neg"}">${num(x.gain)}${x.short ? ' <span class="w">stok kurang</span>' : ""}</td><td>${x.margin.toFixed(1)}%</td><td>${esc(x.sell.city)}</td><td>${x.vol ? fmt(x.vol) : "?"}</td></tr>` + (calcOpen.has(key) ? `<tr class="det"><td colspan="6">${detail(x)}</td></tr>` : "");
        }).join("");
        return `<section class="card"><h2>Perbandingan untung untuk ${fmt(n)}× craft</h2><div class="meta">Urut dari margin tertinggi. Klik baris untuk rincian. Garis hijau = mencapai target untung ${margin}%. ${groups.length} dari ${total} resep enchant .${ench} punya harga lengkap. ${gather ? "Bahan hasil gather dihargai sebesar nilai jualnya." : "Bahan dibeli di kota termurah."} Biaya station dianggap sama untuk semua item.</div>${groups.length ? `<div class="tw"><table class="ct"><tr><th>Item</th><th>Modal</th><th>${gather ? "Selisih vs jual bahan" : "Untung"}</th><th>Margin</th><th>Jual di</th><th>Terjual 24 jam</th></tr>${body}</table></div>` : "Belum ada resep dengan harga lengkap. Buka market bahan dan hasilnya di game."}</section>`;
      }
      function craftTrip(d) {
        const { tax } = crOpts();
        const num = (id) => +$(id).value || 0;
        const cap = Math.max(0, num("#t-mount") + num("#t-base") - num("#t-gear"));
        const capital = $("#t-budget").value === "" ? Infinity : num("#t-budget");
        const lo = num("#t-min"), hi = num("#t-max");
        const rows = [];
        for (const r of d.recipes) {
          if (r.tier < lo || r.tier > hi) continue;
          let top = null;
          for (const c of d.trip[r.id] || []) {
            const gain = c.sell * (1 - tax) - c.buy;
            const max = Math.floor(Math.min(c.max, capital / c.buy));
            if (gain > 0 && max >= 1 && (!top || gain * max > top.gain * top.max))
              top = { r, short: c.short, from: r.mats.map((m) => `${esc(m.name || m.id)}: ${esc(c.from[m.id])}`).join("<br>"), unit: c.buy, gain, sell: { city: c.city, vol24: 1 }, max, perKg: gain / r.kg };
          }
          if (top) rows.push(top);
        }
        rows.sort((a, b) => b.perKg - a.perKg);
        // mixed load for one destination: fill by profit per kg; keep the most profitable city
        let best = { total: 0, list: [], city: "" };
        for (const city of new Set(rows.map((x) => x.sell.city))) {
          let kg = cap, money = capital, total = 0;
          const list = [];
          for (const x of rows.filter((y) => y.sell.city === city)) {
            const q = Math.floor(Math.min(x.max, kg / x.r.kg, money / x.unit));
            if (q < 1) continue;
            kg -= q * x.r.kg; money -= q * x.unit; total += q * x.gain;
            list.push(`<tr><td>${crName(x.r)}<small class="sub" style="display:block">Beli ${x.from}</small></td><td>${fmt(q)}${x.short ? ' <span class="w">dibatasi stok order</span>' : ""}</td><td>${fmt(Math.round(q * x.unit))}</td><td>${fmt(Math.round(q * x.gain))}</td></tr>`);
          }
          if (total > best.total) best = { total, list, city };
        }
        const mix = best.total ? `<div class="range">Untung ${fmt(Math.round(best.total))} silver</div><p>Craft lalu bawa ke <b>${esc(best.city)}</b>:</p><table><tr><th>Item</th><th>Jumlah</th><th>Modal</th><th>Untung</th></tr>${best.list.join("")}</table>` : '<p class="w">Belum ada muatan yang untung. Pastikan harga bahan, harga jual, dan volume 24 jam sudah tersedia.</p>';
        const all = rows.map((x) => `<tr><td>${crName(x.r)}<small class="sub" style="display:block">Beli ${x.from}</small></td><td>${esc(x.sell.city)}</td><td>${fmt(Math.round(x.perKg))}</td><td>${x.sell.vol24 ? fmt(x.max) : "volume belum ada"}${x.short ? ' <span class="w">dibatasi stok order</span>' : ""}</td><td>${fmt(Math.round(x.max * x.gain))}</td></tr>`).join("");
        return `<section class="card"><h2>Saran muatan sekali jalan</h2>${mix}</section><section class="card"><h2>Semua item yang untung (urut untung per kg)</h2><div class="meta">Jumlah dibatasi kapasitas ${fmt(Math.round(cap))} kg, modal, dan porsi dari volume aman harian (sama seperti refining) di kota tujuan, serta stok order. Berat yang dihitung hanya berat hasil, jadi craft dulu sebelum berangkat. Item yang berbagi bahan bisa memakai stok order yang sama. Risiko perjalanan tidak dihitung.</div><table><tr><th>Item</th><th>Jual di</th><th>Untung / kg</th><th>Jumlah</th><th>Total untung</th></tr>${all}</table></section>`;
      }
      function craftStab(d) {
        const { rrr, fee, tax, safe } = crOpts();
        const period = +$("#s-days").value, hold = Math.round(+$("#s-hold").value || 0);
        const today = Math.floor(Date.now() / 86400000);
        const cities = (id) => [...new Set(Object.values(d.daily[id] || {}).flatMap((c) => Object.keys(c)))].filter((c) => !(safe && c === "Caerleon"));
        const at = (id, city, day) => ((d.daily[id] || {})[day] || {})[city];
        const median = (a) => { const x = [...a].sort((p, q) => p - q), m = x.length >> 1; return x.length % 2 ? x[m] : (x[m - 1] + x[m]) / 2; };
        const rows = [];
        for (const r of d.recipes) {
          // one buy city per ingredient for the whole period: the cheapest by median
          const buy = r.mats.map((m) => cities(m.id)
            .map((c) => ({ c, p: median(Object.values(d.daily[m.id]).map((x) => x[c]).filter(Boolean)) }))
            .sort((a, b) => a.p - b.p)[0]);
          if (buy.some((b) => !b)) continue;
          let best = null;
          for (const city of cities(r.id)) {
            const margins = [];
            for (const day of Object.keys(d.daily[r.id]).map(Number)) {
              const sell = at(r.id, city, day);
              if (!sell || day < today - period) continue;
              let cost = fee + r.silver, full = true;
              r.mats.forEach((m, i) => {
                const days = hold ? Array.from({ length: hold }, (_, n) => day - hold + n) : [day];
                const ps = days.map((x) => at(m.id, buy[i].c, x));
                if (ps.some((p) => !p)) full = false;
                else cost += m.n * (m.ret ? 1 - rrr : 1) * (ps.reduce((a, b) => a + b, 0) / ps.length);
              });
              if (full && cost > 0) margins.push((100 * (r.out * sell * (1 - tax) - cost)) / cost);
            }
            if (margins.length < 3) continue;
            const row = { r, city, from: [...new Set(buy.map((b) => b.c))].join(", "), n: margins.length, mid: median(margins), min: Math.min(...margins), up: margins.filter((x) => x > 0).length };
            if (!best || row.mid > best.mid) best = row;
          }
          if (best) rows.push(best);
        }
        rows.sort((a, b) => b.up / b.n - a.up / a.n || b.mid - a.mid);
        const body = rows.map((x) => `<tr class="${x.up / x.n >= 0.9 ? "hit" : ""}"><td>${crName(x.r)}</td><td>${esc(x.from)} → ${esc(x.city)}</td><td>${x.up} dari ${x.n} hari</td><td class="${x.mid > 0 ? "" : "w"}">${x.mid.toFixed(1)}%</td><td class="${x.min > 0 ? "" : "w"}">${x.min.toFixed(1)}%</td></tr>`).join("");
        return `<section class="card"><h2>Stabilitas margin (${period} hari terakhir)</h2><div class="meta">Satu rute tetap per item selama periode. Garis hijau = untung di minimal 90% hari. Butuh data lengkap minimal 3 hari.</div>${rows.length ? `<table><tr><th>Item</th><th>Rute beli → jual</th><th>Hari untung</th><th>Margin tengah</th><th>Margin terburuk</th></tr>${body}</table>` : "Data belum cukup. Buka grafik history bahan dan hasilnya di market game."}</section>`;
      }
      function craftFillKeep() {
        const cur = $("#cr-item").value;
        craftFill();
        const same = (craftList || []).find((r) => r.id === cur.split("@")[0] + (+$("#p-ench").value ? "@" + $("#p-ench").value : ""));
        if (same) $("#cr-item").value = same.id;
      }
      async function craftLoad() {
        if (!craftList) {
          craftList = (await api("/api/craft")).recipes;
          craftFill();
        }
        const crafts = () => {
          const rec = craftList.find((r) => r.id === $("#cr-item").value);
          return Math.max(1, Math.ceil((+$("#p-target").value || 0) / (rec ? rec.out : 1)));
        };
        craftFillKeep();
        if (!$("#cr-item").value) return `<section class="card"><div class="meta">Tidak ada resep untuk enchant ini.</div></section>`;
        return craftHTML(await api("/api/craft?id=" + encodeURIComponent($("#cr-item").value) + "&src=" + crSrc("#p-src") + crQ(crafts()) + "&own=" + encodeURIComponent(Object.entries(crOwn()).map(([k, v]) => k + ":" + v).join(","))));
      }
      /* stock per item, and saved craft plans (kept in this browser) */
      const crLoad = (k, def) => { try { return JSON.parse(store.get(k, "")) || def; } catch (e) { return def; } };
      const crOwn = () => crLoad("craftOwn", {});
      function crPlans() {
        const rows = crLoad("craftPlans", []).map((p, i) => `<tr><td>${esc(p.label)}</td><td><button class="chip" data-cropen="${i}">Buka</button> <button class="chip" data-crdel="${i}">Hapus</button></td></tr>`).join("");
        return `<section class="card"><h2>Rencana craft tersimpan</h2>${rows ? `<table>${rows}</table>` : '<div class="meta">Belum ada.</div>'}<button class="chip" data-crsave="1">Simpan rencana ini</button></section>`;
      }
      function crRedraw() {
        document.activeElement && document.activeElement.blur();
        lastHTML = "";
        tick();
      }
      $("#view").addEventListener("change", (e) => {
        const id = e.target.dataset.own;
        if (!id) return;
        const own = crOwn(), v = Math.max(0, Math.floor(+e.target.value || 0));
        if (v) own[id] = v;
        else delete own[id];
        store.set("craftOwn", JSON.stringify(own));
        lastHTML = "";
        tick();
      });
      $("#view").addEventListener("click", (e) => {
        const b = e.target.closest("[data-crsave], [data-cropen], [data-crdel]");
        if (!b) return;
        const plans = crLoad("craftPlans", []), d = b.dataset;
        if (d.crsave) {
          const rec = craftList.find((r) => r.id === $("#cr-item").value);
          if (!rec) return;
          const all = crOwn(), own = {};
          for (const m of rec.mats) if (all[m.id]) own[m.id] = all[m.id];
          const target = $("#p-target").value;
          plans.push({ label: `${target}× T${rec.tier}.${rec.ench} ${rec.name || rec.id}`, id: rec.id, kind: rec.kind, ench: rec.ench, target, own });
        } else if (d.crdel) plans.splice(+d.crdel, 1);
        else {
          const p = plans[+d.cropen];
          $("#cr-kind").value = p.kind;
          $("#p-ench").value = String(p.ench);
          $("#p-target").value = p.target;
          craftFill();
          $("#cr-item").value = p.id;
          // the plan's stock replaces the current figures for its ingredients
          const own = crOwn();
          for (const m of craftList.find((r) => r.id === p.id).mats) delete own[m.id];
          store.set("craftOwn", JSON.stringify(Object.assign(own, p.own)));
        }
        store.set("craftPlans", JSON.stringify(plans));
        crRedraw();
      });
      function crOpts() {
        const pb = 18 + ($("#c-bonus").checked ? 15 : 0) + ($("#c-focus").checked ? 59 : 0) + (+$("#c-daily").value || 0);
        const mode = $("#c-sell").value === "instant" ? "request" : "offer";
        return { rrr: pb / (100 + pb), fee: +$("#cr-fee").value || 0, mode, safe: $("#c-avoid").checked,
          tax: ($("#c-premium").checked ? 0.04 : 0.08) + (mode === "offer" ? 0.025 : 0), margin: +$("#c-margin").value || 0 };
      }
      const crSrc = (id) => ($(id).value === "both" ? "auto" : $(id).value);
      function crQ(crafts) {
        const o = crOpts();
        return "&crafts=" + crafts + "&rrr=" + o.rrr + "&instant=" + (o.mode === "request" ? 1 : 0) + "&safe=" + (o.safe ? 1 : 0);
      }
      function craftHTML(data){const R=data.recipe,o=crOpts(),n=Math.ceil((+$("#p-target").value||0)/R.out),keep=1-o.rrr;
 const ok=id=>data.prices[id].filter(p=>!(o.safe&&p.city=="Caerleon"));
 let cost=n*(o.fee+R.silver),missing=false,stockExit=0,estExit=false;const own=crOwn();
 const mats=R.mats.map(m=>{const q=data.quote.buy[m.id],best=q&&{city:q.city,avg:q.avg,offer:q.price,short:q.short};
  const need=Math.ceil(n*m.n*(m.ret?keep:1));const have=own[m.id]||0,used=Math.min(have,need),rest=need-used,sale=data.quote.mats[m.id];
  if(best){cost+=rest*best.offer;if(used){stockExit+=used*(sale?sale.price*(1-o.tax):best.offer);estExit=estExit||!sale}}else missing=true;
  return `<tr><td>${esc(m.name||m.id)}</td><td>${fmt(Math.round(need))}</td><td>${best?esc(best.city)+(best.avg?" (history)":"")+(best.short?` <span class="w">stok order kurang ${fmt(best.short)}</span>`:""):'<span class="w">belum ada harga</span>'}</td><td>${best?fmt(Math.round(best.offer)):"-"}</td><td>${best?fmt(Math.round(need*best.offer)):"-"}</td></tr>`}).join("");
 const mode=o.mode,tax=o.tax,units=n*R.out;
 const cap=Math.max(0,(+$("#p-mount").value||0)+(+$("#p-baseKg").value||0)-(+$("#p-gearKg").value||0));
 const haul=cap>0?`Berat hasil ${fmt(Math.ceil(units*R.kg))} kg = ${fmt(Math.ceil(units*R.kg/cap))} trip (kapasitas ${fmt(Math.round(cap))} kg).`:"Isi Max Load mount untuk melihat jumlah trip.";
 const offers=data.quote.sell.map(q=>({city:q.city,avg:q.avg,[mode]:q.price,vol24:(data.prices[R.id].find(p=>p.city===q.city)||{}).vol24}));
 const best=offers.filter(p=>p[mode]>0).sort((a,b)=>b[mode]-a[mode])[0];
 const rev=best?units*best[mode]*(1-tax):0,profit=rev-cost-stockExit,fixed=n*(o.fee+R.silver),matCost=cost-fixed;
 const ready=!missing&&!!best,cls=profit>0?"pos":"neg",name=esc(R.name||R.id);
 const L=ready?[`Target <b>${fmt(units)}× ${name}</b> (${fmt(n)}× craft) · return rate ${(o.rrr*100).toFixed(1)}% · station ${fmt(o.fee)} / craft · dijual di <b>${esc(best.city)}</b> ${fmt(best[mode])}${best.avg?' <span class="sub">(perkiraan history)</span>':""}`,
  `Hasil jual bersih ${fmt(Math.round(rev))} − station ${fmt(Math.round(fixed))} − belanja sisa ${fmt(Math.round(matCost))}${stockExit?` − nilai stok jika dijual ${fmt(Math.round(stockExit))}${estExit?" (perkiraan)":""}`:""} = <b class="${cls}">${fmt(Math.round(profit))}</b> (${(100*profit/(cost+stockExit)).toFixed(1)}% dari modal)`,haul]
  :["Masih ada harga yang kosong. Buka market item yang berstatus “belum ada harga” di bawah."];
 const title=!ready?"Rencana belum bisa dihitung":profit>0?"Rencana untung":"Rencana rugi";
 const copy=`${units}x ${R.name||R.id}\n`+R.mats.map(m=>`beli ${Math.max(0,Math.ceil(n*m.n*(m.ret?keep:1))-(own[m.id]||0))}x ${m.name||m.id}`).join("\n");
 const rows=R.mats.map(m=>{const q=data.quote.buy[m.id],need=Math.ceil(n*m.n*(m.ret?keep:1));
  const have=own[m.id]||0,rest=Math.max(0,need-have),limit=ready&&q&&matCost>0?q.price*(rev-fixed-stockExit)/matCost:0;
  const status=!q?'<span class="neg">belum ada harga</span>':q.short?`<span class="stale">stok order kurang ${fmt(q.short)}</span>`:'<span class="pos">tersedia</span>';
  return `<tr><td>${esc(m.name||m.id)}</td><td>${fmt(need)}</td><td><input type="number" min="0" step="1" style="width:90px" data-own="${esc(m.id)}" value="${have||""}" placeholder="0"></td><td>${fmt(rest)}</td><td>${q?`${fmt(q.price)} <span class="sub">${esc(q.city)}${q.avg?" (history)":""}</span>`:"-"}</td><td>${limit>0?"≤ "+fmt(Math.floor(limit)):"-"}</td><td>${q?fmt(rest*q.price):"-"}</td><td>${status}</td></tr>`}).join("");
 const sells=offers.filter(p=>p[mode]>0).sort((x,y)=>y[mode]-x[mode]).map(p=>{const g=units*p[mode]*(1-tax)-cost-stockExit;
  return `<tr><td>${esc(p.city)}${p.avg?' <span class="sub">(history)</span>':""}</td><td>${fmt(p[mode])}</td><td>${p.vol24?fmt(p.vol24):"?"}</td><td class="${g>0?"pos":"neg"}">${missing?"-":fmt(Math.round(g))}</td><td>${missing||!cost?"-":(100*g/(cost+stockExit)).toFixed(1)+"%"}</td></tr>`}).join("");
 return crPlans()+`<section class="card sumcard ${!ready?"warn":profit>0?"":"bad"}"><h2>${title}</h2><div class="meta">${L.join("<br>")}</div><button class="copy" data-text="${esc(copy)}">Salin ringkasan</button></section>`
  +`<section class="card"><h2>Daftar belanja · ${fmt(units)}× ${name}</h2><div class="tw"><table class="ct pl"><tr><th>Bahan</th><th>Butuh (bersih)</th><th>Stok dimiliki</th><th>Sisa beli</th><th>Harga termurah sekarang</th><th>Batas beli</th><th>Biaya</th><th>Status</th></tr>${rows}</table></div><div class="meta" style="margin-top:8px">Butuh (bersih) = resep × (1 − return rate). <b>Batas beli</b>: di atas harga itu rencana mulai rugi.</div></section>`
  +`<section class="card"><h2>Jual hasil</h2>${sells?`<div class="tw"><table class="ct pl"><tr><th>Kota</th><th>Harga</th><th>Terjual 24 jam</th><th>Untung</th><th>Margin</th></tr>${sells}</table></div>`:'<div class="meta">Belum ada harga jual. Buka market item ini di game.</div>'}</section>`}

      document.addEventListener("input", (e) => {
        const id = e.target.id || "";
        if (!id.startsWith("cr-")) return;
        if (id === "cr-on") {
          craftMode[view] = e.target.value;
          store.set("mode-" + view, e.target.value);
          syncUI();
        }
        if (id === "cr-kind") craftFill();
        lastHTML = "";
        tick();
      });
      syncCalcUI();
      syncPlanUI();
      syncStabUI();
      syncTripUI();
      syncChkUI();
      syncUI();
      tick();
