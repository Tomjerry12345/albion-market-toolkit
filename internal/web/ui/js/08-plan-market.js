      /* Beli bahan lewat buy order, boleh dicampur dengan beli langsung. */
      const boLoad = () => { try { return JSON.parse(store.get("buyOrders", "")) || {}; } catch (e) { return {}; } };
      // orders of one item; a single saved order from before becomes a list
      const boList = (mine) => (mine ? mine.orders || (mine.price || mine.qty ? [mine] : []) : []);
      let boPlan = null; // plan shown, for "Masuk stok"
      function orderHTML(d, pl, rows) {
        boPlan = pl;
        if (!rows.length) return "";
        const all = boLoad();
        // worst case: 2.5% setup when placed and again on every raise
        const cost = (raised) => 1 + 0.025 * (1 + raised);
        const body = rows.map(({ it, top }) => {
          const max = it.target > 0 ? Math.floor(it.target / cost(0)) : 0;
          // raises still affordable if every one ends at this price
          const room = (price, raised) => Math.max(0, Math.floor((it.target / price - 1) / 0.025 + 1e-9) - 1 - raised);
          const times = (n) => (n > 10 ? "lebih dari 10" : n);
          // orders belong to one plan; those saved before go to the oldest matching one
          const okey = planSet.id + "|" + it.id;
          const first = plans.find((p) => p.family === planSet.family && String(p.tier) === String(planSet.tier) && String(p.ench) === String(planSet.ench));
          if (all[it.id] && !all[okey] && first && first.id === planSet.id) {
            all[okey] = all[it.id];
            delete all[it.id];
            store.set("buyOrders", JSON.stringify(all));
          }
          const orders = boList(all[okey]);
          const pending = orders.reduce((n, o) => n + (o.qty || 0), 0);
          const input = (i, key, v) => `<input type="number" min="0" step="1" style="width:80px" data-bo="${esc(okey)}" data-i="${i}" data-key="${key}" value="${v || ""}">`;
          const lines = orders.map((o, i) => {
            const city = o.city || (it.buy && it.buy.city) || Object.keys(top)[0] || "";
            const cities = [...new Set([city, ...Object.keys(top)])].filter(Boolean);
            let status = "—";
            if (o.cancelled) status = `<span class="sub">dibatalkan</span>${o.lost ? `<small class="neg" style="display:block">fee hangus ${fmt(o.lost)}</small>` : ""}`;
            else if (o.placed && !o.qty) status = '<span class="pos">selesai terisi</span>';
            else if (o.price > 0 && it.target > 0) {
              const raised = o.raised || 0, high = top[city] || 0, over = high > o.price;
              const n = room(over ? high + 1 : o.price, raised);
              if (o.price * cost(raised) > it.target) status = '<span class="neg">di atas batas</span>';
              else if (over) status = n > 0 ? `<span class="w">sudah disalip, masih untung naik ${times(n)}×</span>` : '<span class="neg">sudah disalip, jangan naikkan lagi</span>';
              else status = `<span class="pos">belum disalip</span><small class="sub" style="display:block">masih bisa naik ${times(n)}×</small>`;
              status += `<small class="sub" style="display:block">sudah naik ${raised}× · naik berikutnya maks ${fmt(Math.floor(it.target / cost(raised + 1)))}</small>`;
            }
            const first = o.price > 0 ? "" : top[city] && top[city] < max ? `<small class="sub" style="display:block">pasang ${fmt(top[city] + 1)}: bisa naik ${times(room(top[city] + 1, 0))}×</small>` : "";
            const row = `<tr><td><b>${i + 1}</b></td><td><select data-bo="${esc(okey)}" data-i="${i}" data-key="city">${cities.map((c) => `<option${c === city ? " selected" : ""}>${esc(c)}</option>`).join("")}</select><small class="sub" style="display:block">tertinggi: ${top[city] ? fmt(top[city]) : "belum ada data"}</small></td><td>${input(i, "price", o.price)}${first}</td><td>${input(i, "placed", o.placed || o.qty)}</td><td>${input(i, "qty", o.qty).replace('value=""', o.placed ? 'value="0"' : 'value=""')}${o.moved ? `<small class="sub" style="display:block">terisi ${fmt(o.moved)}, sudah masuk stok</small>` : ""}</td><td>${status}</td><td>${o.qty && !o.cancelled ? `<button class="chip" data-boact="cancel" data-id="${esc(okey)}" data-i="${i}">Batalkan sisa</button>` : ""}<button class="chip" data-boact="dup" data-id="${esc(okey)}" data-i="${i}">Duplikat</button><button class="chip" data-boact="del" data-id="${esc(okey)}" data-i="${i}">Hapus</button></td></tr>`;
            return o.cancelled ? row.replace(/<(input|select) /g, "<$1 disabled ") : row;
          }).join("");
          return `<h3>${esc(nm(d, it.id))}</h3><div class="meta">Batas beli langsung ${it.target > 0 ? "≤ " + fmt(it.target) : "-"} · batas buy order ${max ? "≤ <b>" + fmt(max) + "</b>" : "-"} · belum terisi ${fmt(pending)} · boleh beli langsung <b>${fmt(Math.max(0, it.remaining - pending))}</b>${pending > it.remaining ? ' <span class="neg">(order melebihi sisa beli)</span>' : ""}</div>${lines ? `<div class="tw"><table class="ct pl"><tr><th>No.</th><th>Kota</th><th>Harga order</th><th>Order awal</th><th>Sisa order di game</th><th>Status</th><th></th></tr>${lines}</table></div>` : ""}<button class="chip" data-boact="add" data-id="${esc(okey)}">+ Tambah order</button>`;
        }).join("");
        return `<section class="card"><h2>Beli lewat buy order</h2>${body}<div class="meta">Fee dihitung terburuk: 2,5% saat pasang dan tiap kali dinaikkan. Kenaikan terhitung otomatis saat Anda mengubah harga order ke angka lebih tinggi. Jumlah “bisa naik” berlaku kalau harga akhirnya tetap di angka itu; kalau harga terus naik, sisanya berkurang. Isi order awal sekali, lalu perbarui hanya sisa order sesuai yang tampil di game; yang terisi otomatis masuk stok. Order yang dibatalkan di game pakai “Batalkan sisa”: yang sudah terisi tetap di stok dan fee yang hangus ikut dihitung ke modal. “Hapus” hanya untuk salah input. Status hanya seakurat data market yang terakhir terbaca.</div></section>`;
      }
      // add n filled units (negative: take back a wrong figure) to the plan stock
      // n filled units move into the plan stock (negative: a wrong figure is taken
      // back). o.fills remembers [cost, units] so a correction removes exactly what
      // was added; cost 0 = no price yet, recorded once the price is filled in.
      const boCost = (o) => (o.price > 0 ? Math.round(o.price * (1 + 0.025 * (1 + (o.raised || 0))) * 100) / 100 : 0);
      function boLot(kind, cost, n) {
        const lots = lotsOf(kind), same = lots.find((l) => l[0] === cost);
        if (same) same[1] += n;
        else if (n > 0) lots.push([cost, n]);
        if (same && same[1] <= 0) lots.splice(lots.indexOf(same), 1);
      }
      const boKind = (id) => (id.split("|").pop() === boPlan.raw.id ? "raw" : "prev");
      function boStock(id, n, o) {
        if (!n) return;
        const kind = boKind(id);
        moveStock(kind, n);
        // orders from before this version: take their fills as made at the current price
        o.fills = o.fills || (o.moved ? [[boCost(o), o.moved]] : []);
        if (n > 0) {
          const cost = boCost(o);
          o.fills.push([cost, n]);
          if (cost) boLot(kind, cost, n);
        } else
          for (let left = -n; left > 0 && o.fills.length; ) {
            const last = o.fills[o.fills.length - 1], cut = Math.min(left, last[1]);
            if (last[0]) boLot(kind, last[0], -cut);
            last[1] -= cut;
            left -= cut;
            if (!last[1]) o.fills.pop();
          }
        changeLots(kind);
      }
      // a price entered after units were already filled
      function boLatePrice(id, o) {
        const cost = boCost(o), late = (o.fills || []).filter((f) => !f[0]);
        if (!cost || !late.length) return;
        const kind = boKind(id);
        for (const f of late) {
          f[0] = cost;
          boLot(kind, cost, f[1]);
        }
        changeLots(kind);
      }
      function boSave(all) {
        store.set("buyOrders", JSON.stringify(all));
        const f = document.activeElement;
        if (f?.tagName === "SELECT") f.blur();
        else if (f?.dataset.bo) f.defaultValue = f.value;
        lastHTML = "";
        tick();
      }
      $("#view").addEventListener("change", (e) => {
        const { bo, key, i } = e.target.dataset;
        if (!bo) return;
        const all = boLoad(), v = key === "city" ? e.target.value : Math.max(0, Math.floor(+e.target.value || 0));
        const orders = boList(all[bo]), o = orders[i];
        // the shown fields must belong to the plan that is open
        if (!o || !boPlan || !bo.startsWith(planSet.id + "|")) return;
        // a higher price is one more raise; a lower one takes a mistyped raise back
        if (key === "price" && o.price > 0 && v > 0 && v !== o.price) o.raised = Math.max(0, (o.raised || 0) + (v > o.price ? 1 : -1));
        if (key === "qty" || key === "placed") {
          if (e.target.value === "") return boSave(all); // cleared box: change nothing
          const moved = o.moved || 0, placed = o.placed || o.qty || 0;
          if (key === "placed" || !placed) {
            // the order size itself: the stock does not change
            o.placed = Math.max(v, moved);
            o.qty = o.placed - moved;
          } else if (v <= placed) {
            boStock(bo, placed - v - moved, o);
            o.placed = placed;
            o.moved = placed - v;
            o.qty = v;
          } // a remainder above the order size is a typo: keep the old figure
        } else {
          o[key] = v;
          if (key === "price") boLatePrice(bo, o);
        }
        all[bo] = { orders };
        boSave(all);
      });
      $("#view").addEventListener("click", (e) => {
        const b = e.target.closest("[data-boact]");
        if (!b) return;
        const { boact, id, i } = b.dataset, all = boLoad(), orders = boList(all[id]);
        if (boact === "add") orders.push({});
        else if (boact === "dup") {
          // a new order with the same city, price and size; nothing filled yet
          const o = orders[i];
          if (!o) return;
          const size = o.placed || o.qty || 0;
          orders.push({ city: b.closest("tr").querySelector("select").value, price: o.price, placed: size, qty: size });
        }
        else if (boact === "cancel") {
          const o = orders[i];
          if (!o) return;
          // the silver for the unfilled units comes back, the setup fee does not
          o.lost = o.price > 0 ? Math.round(SETUP * o.price * (1 + (o.raised || 0)) * (o.qty || 0)) : 0;
          o.qty = 0;
          o.cancelled = true;
        } else orders.splice(+i, 1);
        all[id] = { orders };
        boSave(all);
      });
      /* Jual hasil: sell order (setup 2,5% saat pasang dan tiap ubah harga, pajak saat laku) dan jual langsung (pajak saja). */
      const SETUP = 0.025;
      const soLoad = () => { try { return JSON.parse(store.get("sellOrders", "")) || {}; } catch (e) { return {}; } };
      const taxRate = () => ($("#c-premium").checked ? 0.04 : 0.08);
      function sellHTML(d, pl, mk) {
        const key = planSet.id + "|" + pl.refId;
        const data = soLoad()[key] || {}, orders = data.orders || [], direct = data.direct || [];
        const low = mk.low || {}, top = mk.top || {}, tax = taxRate(), pct = tax * 100;
        const cities = [...new Set([...Object.keys(low), ...Object.keys(top), pl.refSell && pl.refSell.city].filter(Boolean))];
        const lost = Object.entries(boLoad()).reduce((n, [k, v]) => n + ([pl.raw.id, pl.prev.id].some((x) => x && k === planSet.id + "|" + x) ? boList(v).reduce((m, o) => m + (o.lost || 0), 0) : 0), 0);
        const cost = lost + pl.buyTotal + (pl.boughtTotal || 0) + pl.feeTotal + [pl.raw, pl.prev].reduce((n, x) => n + (x.used > 0 ? x.basis || x.exit : 0), 0);
        const auto = pl.verdict === "none" ? 0 : Math.ceil(cost / pl.target);
        // lock the modal once all materials are in, so emptying the stock later does not change it
        const costsKnown = [pl.raw, pl.prev].every((x) => !(x.used > 0) || x.basis > 0);
        if (pl.complete && auto && (costsKnown || !data.locked) && data.locked !== auto) {
          const all = soLoad();
          data.locked = auto;
          all[key] = data;
          store.set("sellOrders", JSON.stringify(all));
        }
        const useLock = data.locked && (pl.complete ? !costsKnown : orders.length + direct.length > 0);
        const modal = useLock ? data.locked : auto;
        const margin = (pl.targetMargin || 0) / 100;
        const attr = (list, i, k) => `data-so="${esc(key)}" data-list="${list}" data-i="${i}" data-key="${k}"`;
        const num = (list, i, k, v, off) => `<input type="number" min="0" step="1" style="width:90px" ${attr(list, i, k)} value="${v === 0 || v ? v : ""}"${off ? " disabled" : ""}>`;
        const citySel = (list, i, city) => `<select ${attr(list, i, "city")}>${[...new Set([city, ...cities])].filter(Boolean).map((c) => `<option${c === city ? " selected" : ""}>${esc(c)}</option>`).join("")}</select>`;
        const btn = (act, i, label) => `<button class="chip" data-soact="${act}" data-id="${esc(key)}" data-i="${i}">${label}</button>`;
        const sub = (t, cls) => `<small class="${cls || "sub"}" style="display:block">${t}</small>`;
        let units = 0, gross = 0, fees = 0, pending = 0, waiting = 0;

        const sellRows = orders.map((o, i) => {
          const city = o.city || (pl.refSell && pl.refSell.city) || cities[0] || "";
          const sold = o.sold || 0, qty = o.qty || 0;
          units += sold; gross += o.gross || 0; fees += o.fee || 0;
          if (o.price > 0) { pending += qty; waiting += qty * o.price; }
          let status = "—", floor = "—";
          if (o.placed && !qty) status = `<span class="pos">${o.cancelled ? "dibatalkan" : "habis terjual"}</span>`;
          else if (o.price > 0) {
            const l = low[city] || 0;
            status = l && l < o.price ? `<span class="neg">disalip: ${fmt(l)}</span>` : '<span class="pos">belum disalip</span>';
            if (l && l < o.price && qty) {
              const next = l - 1, fee = Math.round(SETUP * next * qty);
              status += sub(`turun ke ${fmt(next)}: fee baru ${fmt(fee)}`);
              if (modal && next * (1 - tax - SETUP) < modal + (o.carry || 0)) status += sub("di bawah impas, jangan ikut turun", "neg");
              if (top[city]) status += sub(`jual langsung ${fmt(top[city])}: bersih ${fmt(Math.round(top[city] * qty * (1 - tax)))} · turun harga: ${fmt(Math.round(next * qty * (1 - tax) - fee))}`);
            }
          }
          if (modal && qty) {
            const at = (m) => Math.ceil((modal * (1 + m) + (o.carry || 0)) / (1 - tax - SETUP));
            floor = `<b>${fmt(at(0))}</b>${margin ? sub(`margin ${pl.targetMargin}%: ${fmt(at(margin))}`) : ""}`;
          }
          return `<tr><td><b>${i + 1}</b></td><td>${citySel("orders", i, city)}${sub(`jual termurah: ${low[city] ? fmt(low[city]) : "belum ada data"}`)}</td><td>${num("orders", i, "price", o.price || "", o.cancelled)}${o.changes ? sub(`diubah ${o.changes}×`) : ""}</td><td>${num("orders", i, "placed", o.placed || "", o.cancelled)}</td><td>${num("orders", i, "qty", o.placed ? qty : "", !(o.price > 0 && o.placed) || o.cancelled)}${sold ? sub(`laku ${fmt(sold)}`) : ""}</td><td>${fmt(Math.round(o.fee || 0))}</td><td>${floor}</td><td>${status}</td><td>${o.undo ? btn("undo", i, "Batal ubah harga") : ""}${qty ? btn("cancel", i, "Batalkan sisa") : ""}${btn("dup", i, "Duplikat")}${btn("del", i, "Hapus")}</td></tr>`;
        }).join("");

        const directRows = direct.map((o, i) => {
          const city = o.city || cities[0] || "", price = o.price || 0, qty = o.qty || 0;
          if (price > 0) { units += qty; gross += price * qty; } // a row without a price is not a sale yet
          const net = price * qty * (1 - tax);
          return `<tr><td>${citySel("direct", i, city)}${sub(`beli tertinggi: ${top[city] ? fmt(top[city]) : "belum ada data"}`)}</td><td>${num("direct", i, "price", price || "")}</td><td>${num("direct", i, "qty", qty || "")}</td><td>${fmt(Math.round(price * qty * tax))}</td><td><b>${fmt(Math.round(net))}</b></td><td>${modal && qty && price ? `<span class="${net >= modal * qty ? "pos" : "neg"}">${money(Math.round(net - modal * qty))}</span>` : "—"}</td><td>${btn("deldirect", i, "Hapus")}</td></tr>`;
        }).join("");

        const taxSum = gross * tax, net = gross - taxSum - fees, profit = Math.round(net - units * modal);
        const left = pl.target - units - pending;
        const sum = [
          `Laku <b>${fmt(units)}</b> · masih di order <b>${fmt(pending)}</b> · dari target ${fmt(pl.target)} belum dipasang <b>${fmt(Math.max(0, left))}</b>${left < 0 ? ' <span class="neg">(melebihi target)</span>' : ""}`,
          `Kotor ${fmt(Math.round(gross))} − pajak ${pct}% ${fmt(Math.round(taxSum))} − setup fee ${fmt(Math.round(fees))} = bersih <b>${fmt(Math.round(net))}</b>`,
        ];
        const result = (v) => `<b class="${v >= 0 ? "pos" : "neg"}">${v >= 0 ? "untung" : "rugi"} ${fmt(Math.abs(v))}</b>`;
        if (modal && units) sum.push(`Yang sudah laku (modal ${fmt(units)} unit dan semua setup fee dipotong): ${result(profit)}`);
        else if (fees) sum.push(`Belum ada yang laku. Setup fee ${fmt(Math.round(fees))} sudah dibayar.`);
        if (modal && pending) sum.push(`Kalau sisa order laku di harga sekarang, total: ${result(Math.round(profit + waiting * (1 - tax) - pending * modal))}`);

        return `<section class="card"><h2>Jual hasil · ${esc(nm(d, pl.refId))}</h2>
          <div class="meta">Modal per unit: <b>${modal ? fmt(modal) : "belum bisa dihitung"}</b> ${useLock ? "(terkunci)" : pl.complete ? "" : "(perkiraan, bahan belum lengkap)"}<br>${sum.join("<br>")}</div>
          <h3>Sell order</h3>${sellRows ? `<div class="tw"><table class="ct pl"><tr><th>No.</th><th>Kota</th><th>Harga order</th><th>Jumlah dipasang</th><th>Sisa di game</th><th>Setup fee terbayar</th><th>Batas turun (impas)</th><th>Status</th><th></th></tr>${sellRows}</table></div>` : ""}${btn("add", 0, "+ Tambah sell order")}
          <h3>Jual langsung</h3>${directRows ? `<div class="tw"><table class="ct pl"><tr><th>Kota</th><th>Harga</th><th>Jumlah</th><th>Pajak</th><th>Bersih</th><th>Untung / rugi</th><th></th></tr>${directRows}</table></div>` : ""}${btn("adddirect", 0, "+ Catat jual langsung")}
          <div class="meta">Sell order: setup fee 2,5% saat pasang, ditambah 2,5% × harga baru × sisa setiap kali harga diubah; pajak ${pct}% saat laku. Jual langsung: pajak ${pct}% saja. Isi harga dan jumlah dipasang sekali, lalu cukup perbarui “Sisa di game”. “Batas turun” sudah memperhitungkan fee yang terbayar dan fee perubahan berikutnya. “Hapus” membuang seluruh catatan order (untuk salah input); order yang dibatalkan di game pakai “Batalkan sisa” agar fee-nya tetap terhitung.</div></section>`;
      }
      // charge the setup fee on what is still listed, at the order's current price
      function soCharge(o) {
        o.fee = (o.fee || 0) + SETUP * o.price * o.qty;
        o.carry = (o.carry || 0) + SETUP * o.price;
      }
      function soEdit(o, key, v) {
        if (key === "price") {
          if (!v || v === o.price) return;
          const listed = o.price > 0 && o.qty > 0;
          if (listed) o.undo = { price: o.price, fee: o.fee || 0, carry: o.carry || 0, changes: o.changes || 0 };
          o.price = v;
          if (o.qty > 0) soCharge(o);
          if (listed) o.changes = (o.changes || 0) + 1;
        } else if (key === "placed") {
          const before = o.placed || 0;
          o.placed = Math.max(v, o.sold || 0);
          o.qty = o.placed - (o.sold || 0);
          delete o.undo;
          // correcting the order size moves the fee by the difference
          if (o.price > 0) {
            o.carry = o.carry || SETUP * o.price;
            o.fee = Math.max(0, (o.fee || 0) + (o.placed - before) * o.carry);
          }
        } else if (key === "qty") {
          if (!(o.price > 0) || v > o.placed) return;
          const fills = (o.fills = o.fills || []);
          let n = o.qty - v; // units sold since the last update (negative: correction)
          if (n > 0) fills.push([o.price, n]);
          for (; n < 0 && fills.length; ) {
            const last = fills[fills.length - 1], cut = Math.min(-n, last[1]);
            last[1] -= cut;
            n += cut;
            if (!last[1]) fills.pop();
          }
          o.qty = v;
          o.sold = fills.reduce((s, f) => s + f[1], 0);
          o.gross = fills.reduce((s, f) => s + f[0] * f[1], 0);
          delete o.undo;
        } else o[key] = v;
      }
      function soSave(all) {
        store.set("sellOrders", JSON.stringify(all));
        const f = document.activeElement;
        if (f?.tagName === "SELECT") f.blur();
        else if (f?.dataset.so) f.defaultValue = f.value;
        lastHTML = "";
        tick();
      }
      $("#view").addEventListener("change", (e) => {
        const { so, list, key, i } = e.target.dataset;
        if (!so || !so.startsWith(planSet.id + "|")) return;
        const all = soLoad(), data = all[so] || (all[so] = {});
        const v = key === "city" ? e.target.value : Math.max(0, Math.floor(+e.target.value || 0));
          const o = (data[list] || [])[i];
          if (!o || (key !== "city" && e.target.value === "")) return soSave(all);
          // keep the city shown on screen, so it does not move with the market
          o.city = o.city || e.target.closest("tr").querySelector("select").value;
          if (list === "orders") soEdit(o, key, v);
          else o[key] = v;
        soSave(all);
      });
      $("#view").addEventListener("click", (e) => {
        const b = e.target.closest("[data-soact]");
        if (!b) return;
        const { soact, id, i } = b.dataset, all = soLoad(), data = all[id] || (all[id] = {});
        const orders = (data.orders = data.orders || []), direct = (data.direct = data.direct || []);
        const o = orders[i];
        if (soact === "add") orders.push({});
        else if (soact === "dup" && o) {
          const size = o.placed || 0;
          const copy = { city: b.closest("tr").querySelector("select").value, price: o.price, placed: size, qty: size };
          if (copy.price > 0 && size) soCharge(copy);
          orders.push(copy);
        }
        else if (soact === "adddirect") direct.push({});
        else if (soact === "del") orders.splice(+i, 1);
        else if (soact === "deldirect") direct.splice(+i, 1);
        else if (soact === "cancel" && o) { o.qty = 0; o.cancelled = true; delete o.undo; }
        else if (soact === "undo" && o && o.undo) { Object.assign(o, o.undo); delete o.undo; }
        soSave(all);
      });
      /* Beli barang jadi, dibandingkan dengan menyelesaikan refine. */
      function directHTML(d, pl, q) {
        const name = esc(nm(d, pl.refId)), head = `<section class="card"><h2>Beli jadi vs refine · ${fmt(pl.target - (pl.bought || 0))}× ${name}</h2><div class="meta">`;
        if (!q) return head + "Belum ada harga barang jadi. Buka market item ini di game.</div></section>";
        const n = pl.target - (pl.bought || 0), cost = n * q.price, gain = n * pl.revenue - cost;
        if (n <= 0) return "";
        const margin = pl.targetMargin || 0;
        const limit = Math.floor(pl.revenue / (1 + margin / 100));
        const h = pl.haul, L = [];
        L.push(`Beli di <b>${esc(q.city)}</b> ${fmt(q.price)} per buah${q.avg ? " (history)" : ""}, total <b>${fmt(cost)}</b>.`);
        if (q.short) L.push(`<span class="neg">Stok order kurang ${fmt(q.short)} unit, jadi totalnya hanya perkiraan.</span>`);
        L.push(`Batas beli ≤ <b>${fmt(limit)}</b> (untung ≥ ${margin}%), impas ${fmt(pl.revenue)}.`);
        if (h && h.refKg && h.mountKg) L.push(`Bobot ${fmt(Math.ceil(n * h.refKg))} kg = ${fmt(Math.ceil((n * h.refKg) / h.mountKg - 1e-9))} trip belanja.`);
        if (pl.refSell) {
          L.push(`Kalau dijual di ${esc(pl.refSell.city)}: ${gain >= 0 ? "untung" : "rugi"} <b class="${gain > 0 ? "pos" : "neg"}">${fmt(Math.abs(gain))}</b> (${((100 * gain) / cost).toFixed(1)}%).`);
          if (pl.verdict !== "none" && !q.short) {
            const refine = pl.profit - ((pl.bought || 0) * pl.revenue - (pl.boughtTotal || 0));
            const diff = refine - gain;
            L.push(`Selesaikan refine: <b>${fmt(refine)}</b> · beli jadi: <b>${fmt(gain)}</b> → <b>${diff >= 0 ? "refine" : "beli jadi"}</b> lebih untung ${fmt(Math.abs(diff))}.`);
          }
        }
        return head + L.join("<br>") + "</div></section>";
      }
