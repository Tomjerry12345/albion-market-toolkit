      function tripQS() {
        const c = calcSet,
          t = tripSet,
          e = (v) => encodeURIComponent(v === "" || v == null ? 0 : v);
        return (
          "?mountKg=" +
          e(t.mount) +
          "&baseKg=" +
          e(t.base) +
          "&gearKg=" +
          e(t.gear) +
          "&budget=" +
          e(t.budget) +
          "&sellDays=" +
          e(t.days || 1) +
          "&sellAvg=" +
          e(t.avg || 0) +
          "&volShare=" +
          (t.share === "" || t.share == null ? 25 : e(t.share)) +
          "&minTier=" +
          t.min +
          "&maxTier=" +
          t.max +
          "&from=" +
          encodeURIComponent(t.from) +
          "&to=" +
          encodeURIComponent(t.to) +
          (t.fam ? "&fam=" + t.fam : "") +
          "&src=" +
          t.src +
          "&ench=" +
          c.ench +
          "&rate=" +
          e(c.rate) +
          "&daily=" +
          c.daily +
          "&bonus=" +
          (c.bonus ? 1 : 0) +
          "&focus=" +
          (c.focus ? 1 : 0) +
          "&premium=" +
          (c.premium ? 1 : 0) +
          "&avoid=" +
          (c.avoid ? 1 : 0) +
          "&instant=" +
          (c.sell === "instant" ? 1 : 0)
        );
      }
      const tripKind = (k) =>
        k === "raw"
          ? tx("Mentah")
          : k === "refined"
            ? tx("Refined")
            : tx("Refine lalu jual");
      const tripLimit = (k) =>
        k === "kg"
          ? tx("muatan penuh")
          : k === "stock"
            ? tx("stok di kota beli")
            : k === "book"
              ? tx("order beli di kota jual")
              : k === "sales"
                ? tx("terjual per hari")
                : tx("modal habis");
      function tripItem(d, l) {
        const cls =
          l.kind === "refine" ? "refine" : l.kind === "raw" ? "raw" : "up";
        let sub = "";
        if (l.kind === "refine")
          sub = `<br><small class="sub">${tx("beli {0} × {1}", [fmt(l.rawUnits), esc(nm(d, l.rawId))])}${l.prevUnits ? " + " + fmt(l.prevUnits) + " × " + esc(nm(d, l.prevId)) : ""}</small>`;
        return `${esc(nm(d, l.itemId))} <span class="badge ${cls}">${tripKind(l.kind)}</span>${sub}`;
      }
      function tripFlags(l) {
        return (
          (l.sellAvg
            ? `<br><small class="sub">${tx("jual: rata-rata history")}</small>`
            : "") +
          (l.est
            ? `<br><small class="stale">${tx("≈ sebagian harga dari history")}</small>`
            : "") +
          (l.short
            ? `<br><small class="stale">${tx("⚠ order tidak cukup untuk semua")}</small>`
            : "")
        );
      }
      function tripSafe(l) {
        const lab =
          { ok: tx("Aman"), warn: tx("Hati-hati"), risky: tx("Rawan") }[
            l.safe
          ] || "";
        const cls =
          { ok: "refine", warn: "raw", risky: "loss" }[l.safe] || "none";
        const msg = {
          volume: tx("belum ada history penjualan"),
          share: tx("muatan {0}% dari volume aman harian", [spct(l.sharePct)]),
          days: tx("hanya {0} dari 7 hari ada penjualan", [l.activeDays]),
          spread: tx("harga 24 jam berayun {0}%", [spct(l.spread24)]),
          age: tx("data kota jual berumur {0} jam", [l.ageH]),
        };
        const why = (l.safeWhy || []).map((k) => msg[k]).filter(Boolean);
        const tip = why.length
          ? why.join(" · ")
          : tx("muatan {0}% dari volume aman harian", [spct(l.sharePct)]);
        return `<span class="badge ${cls}" title="${esc(tip)}">${lab}</span><br><small class="${why.length ? "stale" : "sub"}">${esc(tip)}</small>`;
      }
      function tripCells(d, l) {
        const qty =
          fmt(l.units) + (l.kind === "refine" ? " " + tx("craft") : "");
        const vol = l.hasVolume
          ? `<b>${fmt(l.perDay)}</b> ${tx("/ hari")}<br><small class="sub">${tx("aman: {0} / hari", [fmt(l.safeDay)])}</small>`
          : `<span class="none">${tx("belum ada history")}</span>`;
        return {
          qty: `${qty}${tripFlags(l)}`,
          kg: fmt(Math.round(l.kg * 10) / 10),
          cost: fmt(l.cost),
          net: fmt(l.revenue),
          profit: `<b class="${l.profit >= 0 ? "pos" : "neg"}">${money(l.profit)}</b><br><small class="sub">${spct(l.marginPct)}%</small>`,
          pkg: `<b>${fmt(Math.round(l.profitKg))}</b>`,
          vol,
          lim: tripLimit(l.limit),
          safe: tripSafe(l),
        };
      }
      function tripHTML(d) {
        if (d.error)
          return `<section class="card sumcard warn"><h2>${tx("Muatan trip belum bisa dihitung")}</h2><div class="meta">${esc(d.error)}</div></section>`;
        const t = d.trip;
        if (!t.candidates)
          return `<section class="card sumcard warn"><h2>${tx("Belum ada harga untuk dibandingkan")}</h2><div class="meta">${tx("Cari bahan mentah dan refined di Market (beberapa kota) supaya harganya tertangkap, lalu buka tab ini lagi.")}</div></section>`;
        if (!t.rank.length && !t.route)
          return `<section class="card sumcard warn"><h2>${tx("Tidak ada muatan yang untung di harga sekarang")}</h2><div class="meta">${tx("Coba kota lain, tier lain, atau kurangi pembatas (modal, hari penjualan).")}</div></section>`;
        let out = "";
        const r = t.route;
        if (r) {
          const pct = r.capKg > 0 ? Math.round((r.kg / r.capKg) * 100) : 0;
          out += `<section class="card sumcard"><h2>${tx("Muatan campuran terbaik: beli di {0} → jual di {1}", [esc(r.buy), esc(r.sell)])}</h2><div class="meta">${tx("Untung {0} · modal {1} · bobot {2} dari {3} kg ({4}%) · {5} per kg", ['<b class="pos">' + money(r.profit) + "</b>", fmt(r.cost), fmt(Math.round(r.kg * 10) / 10), fmt(Math.round(r.capKg * 10) / 10), pct, "<b>" + fmt(Math.round(r.profitKg)) + "</b>"])}</div>`;
          out += `<div class="tw"><table class="ct pv"><tr><th>${tx("Item")}</th><th>${tx("Jumlah")}</th><th>${tx("Bobot (kg)")}</th><th>${tx("Modal")}</th><th>${tx("Hasil jual bersih")}</th><th>${tx("Untung")}</th><th>${tx("Untung / kg")}</th><th>${tx("Terjual / hari")}</th><th>${tx("Kepastian laku")}</th><th>${tx("Dibatasi oleh")}</th></tr>`;
          out += r.lines
            .map((l) => {
              const c = tripCells(d, l);
              return `<tr><td>${tripItem(d, l)}</td><td>${c.qty}</td><td>${c.kg}</td><td>${c.cost}</td><td>${c.net}</td><td>${c.profit}</td><td>${c.pkg}</td><td>${c.vol}</td><td>${c.safe}</td><td>${c.lim}</td></tr>`;
            })
            .join("");
          out += `</table></div></section>`;
          if (t.routes.length > 1)
            out += `<section class="card"><h2>${tx("Rute lain yang layak")}</h2><div class="tw"><table class="ct pv"><tr><th>${tx("Beli di")}</th><th>${tx("Jual di")}</th><th>${tx("Untung")}</th><th>${tx("Modal")}</th><th>${tx("Bobot (kg)")}</th><th>${tx("Jumlah jenis")}</th></tr>${t.routes
              .map(
                (x) =>
                  `<tr><td>${esc(x.buy)}</td><td>${esc(x.sell)}</td><td><b class="${x.profit >= 0 ? "pos" : "neg"}">${money(x.profit)}</b></td><td>${fmt(x.cost)}</td><td>${fmt(Math.round(x.kg * 10) / 10)}</td><td>${fmt(x.lines)}</td></tr>`,
              )
              .join("")}</table></div></section>`;
        }
        if (t.rank.length) {
          out += `<section class="card"><h2>${tx("Peringkat: untung terbesar per satu kali trip (tiap barang di rute terbaiknya sendiri)")}</h2><div class="tw"><table class="ct pv"><tr><th>#</th><th>${tx("Item")}</th><th>${tx("Rute")}</th><th>${tx("Jumlah")}</th><th>${tx("Bobot (kg)")}</th><th>${tx("Modal")}</th><th>${tx("Untung")}</th><th>${tx("Untung / kg")}</th><th>${tx("Terjual / hari")}</th><th>${tx("Kepastian laku")}</th><th>${tx("Dibatasi oleh")}</th></tr>`;
          out += t.rank
            .map((l, i) => {
              const c = tripCells(d, l);
              return `<tr><td>${i + 1}</td><td>${tripItem(d, l)}</td><td>${esc(l.buy)} → ${esc(l.sell)}</td><td>${c.qty}</td><td>${c.kg}</td><td>${c.cost}</td><td>${c.profit}</td><td>${c.pkg}</td><td>${c.vol}</td><td>${c.safe}</td><td>${c.lim}</td></tr>`;
            })
            .join("");
          out += `</table></div></section>`;
        }
        out += `<div class="hint" style="margin-top:10px">${tx("Untung per kg = untung per unit ÷ bobot per unit. Jumlah yang dibawa = yang terkecil dari muatan, stok kota beli, order beli kota jual, terjual per hari × {0} hari, dan modal. Harga dihitung untuk jumlah muatan penuh, jadi agak konservatif; muatan campuran dihitung ulang sesuai jumlah akhir.", [fmt(t.sellDays)])}</div><div class="hint" style="margin-top:6px">${tx("Volume aman = persentil 25 dari terjual per hari selama 7 hari (hari tanpa penjualan dihitung 0). Dengan porsi {0}%, kota jual hanya diberi {0}% dari volume aman itu. Kepastian laku dinilai dari yang terburuk di antara: porsi volume (aman ≤ 30%, rawan > 60%), hari ada penjualan (aman ≥ 5 dari 7, rawan < 3), ayunan harga 24 jam (aman ≤ 15%, rawan > 35%), dan umur data kota jual (aman ≤ 6 jam, rawan > 24 jam). Uji dengan muatan kecil dulu.", [t.volShare > 0 ? fmt(t.volShare) : "100"])}</div>`;
        return out;
      }
      function fillTripCities() {
        const cities = [
          "Thetford",
          "Lymhurst",
          "Bridgewatch",
          "Caerleon",
          "Martlock",
          "Fort Sterling",
          "Brecilien",
        ];
        for (const el of document.querySelectorAll(".trip-city"))
          if (!el.options.length)
            el.innerHTML =
              `<option value="">${tx("Otomatis (terbaik)")}</option>` +
              cities.map((c) => `<option>${esc(c)}</option>`).join("");
      }
      function syncTripUI() {
        fillTripCities();
        $("#t-fam").value = tripSet.fam;
        $("#t-min").value = tripSet.min;
        $("#t-max").value = tripSet.max;
        $("#t-mount").value = tripSet.mount;
        $("#t-base").value = tripSet.base;
        $("#t-gear").value = tripSet.gear;
        $("#t-budget").value = tripSet.budget;
        $("#t-days").value = tripSet.days;
        $("#t-from").value = tripSet.from;
        $("#t-to").value = tripSet.to;
        $("#t-src").value = tripSet.src;
        $("#t-avg").value = tripSet.avg || "0";
        $("#t-share").value = tripSet.share == null ? "25" : tripSet.share;
      }
      let tTimer = null;
      function onTripInput() {
        tripSet.fam = $("#t-fam").value;
        tripSet.min = $("#t-min").value;
        tripSet.max = $("#t-max").value;
        tripSet.mount = $("#t-mount").value;
        tripSet.base = $("#t-base").value;
        tripSet.gear = $("#t-gear").value;
        tripSet.budget = $("#t-budget").value;
        tripSet.days = $("#t-days").value;
        tripSet.from = $("#t-from").value;
        tripSet.to = $("#t-to").value;
        tripSet.src = $("#t-src").value;
        tripSet.avg = $("#t-avg").value;
        tripSet.share = $("#t-share").value;
        store.set("trip", JSON.stringify(tripSet));
        clearTimeout(tTimer);
        tTimer = setTimeout(() => {
          lastHTML = "";
          tick();
        }, 250);
      }
