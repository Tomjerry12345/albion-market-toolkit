      /* ---------- Rencana belanja ---------- */
      const PLAN_KEYS = [
        "name",
        "fam",
        "tier",
        "ench",
        "target",
        "rawOwned",
        "prevOwned",
        "bought",
        "boughtCost",
        "rawCost",
        "prevCost",
        "mount",
        "mountTier",
        "pie",
        "shoeKg",
        "baseKg",
        "gearKg",
        "trips",
        "src",
        "oxOn",
        "oxTier",
        "oxAt",
        "oxNext",
        "oxQty",
        "oxKg",
        "oxDist",
        "oxTp",
        "oxMult",
        "oxFactor",
        "oxRide",
        "oxSilver",
      ];
      const PLAN_ERR = {
        "unknown family": tx("Jenis bahan tidak dikenal."),
        "tier must be 2..8": tx("Tier harus antara T2 dan T8."),
        "target must be at least 1": tx("Target minimal 1."),
        "this tier has no enchanted version": tx(
          "Versi enchant baru ada mulai T4 dan tidak ada untuk balok batu. Ubah “Enchant bahan” atau tier-nya.",
        ),
      };
      const PL_STATUS = {
        done: [tx("lengkap"), "sub"],
        safe: [tx("✔ aman"), "pos"],
        thin: [tx("⚠ tipis"), "stale"],
        over: [tx("✗ di atas impas"), "neg"],
        short: [tx("⚠ pasar kurang"), "neg"],
        nolimit: [tx("✗ tidak untung"), "neg"],
        noprice: [tx("belum ada harga"), "stale"],
      };
      const pct1 = (x) =>
        (Math.round(x * 10) / 10).toFixed(1).replace(".", DEC);
      const spct = (x) => (x < 0 ? "−" : "") + pct1(Math.abs(x));
      const planSigOf = (p) => p.fam + ":" + p.tier + ":" + p.ench;
      const planSig = () => planSigOf(planSet);
      function planQSFor(p) {
        const c = calcSet,
          e = (v) => encodeURIComponent(v === "" || v == null ? 0 : v);
        const mount =
          p.mount === "" || p.mount == null
            ? ""
            : "&mountKg=" + encodeURIComponent(p.mount);
        return (
          "?fam=" +
          p.fam +
          "&tier=" +
          p.tier +
          "&target=" +
          e(p.target || 1) +
          "&rawOwned=" +
          e(p.rawOwned) +
          "&prevOwned=" +
          e(p.prevOwned) +
          "&bought=" +
          e(p.bought) +
          "&boughtCost=" +
          e(p.boughtCost) +
          "&rawCost=" +
          e(p.rawCost) +
          "&prevCost=" +
          e(p.prevCost) +
          mount +
          "&baseKg=" +
          e(p.baseKg) +
          "&gearKg=" +
          e(p.gearKg) +
          "&trips=" +
          e(p.trips || 1) +
          "&relists=0" +
          "&src=" +
          p.src +
          "&ench=" +
          p.ench +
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
          (c.sell === "instant" ? 1 : 0) +
          "&margin=" +
          e(c.margin)
        );
      }
      const planQS = () => planQSFor(planSet);
      function limitCell(it) {
        if (it.max <= 0)
          return (
            '<span class="neg">' +
            tx("tidak untung di harga berapa pun") +
            "</span>"
          );
        return `<span class="cell">${it.target > 0 ? "≤ <b>" + fmt(it.target) + "</b>" : '<span class="neg">' + tx("target tidak tercapai") + "</span>"}<small>${tx("impas {0}", [fmt(it.max)])}</small></span>`;
      }
      function planRow(d, pl, it, role) {
        if (!it.id) return "";
        const st = PL_STATUS[it.status] || ["", ""];
        const lim =
          pl.verdict !== "none" && it.remaining > 0
            ? limitCell(it)
            : '<span class="sub">—</span>';
        return `<tr><td><b>${esc(nm(d, it.id))}</b><small class="sub" style="display:block">${role}</small></td>
    <td>${fmt(it.need)}<small class="sub" style="display:block">${tx("sekali craft: {0}", [fmt(it.gross)])}</small></td>
    <td>${fmt(it.used)}${it.surplus ? `<small class="stale" style="display:block">${tx("lebih {0}", [fmt(it.surplus)])}</small>` : ""}</td>
    <td><b>${fmt(it.remaining)}</b></td>
    <td>${it.remaining > 0 ? priceCell(it.buy, it.noData, null, true) : '<span class="sub">—</span>'}</td>
    <td>${lim}</td>
    <td>${it.remaining > 0 && it.buy ? fmt(it.cost) : "—"}</td>
    <td><span class="${st[1]}">${st[0]}</span>${it.short > 0 ? `<small class="neg" style="display:block">${tx("kurang {0} unit di pasar", [fmt(it.short)])}</small>` : ""}</td></tr>`;
      }
      /* Angkutan: berapa trip dengan mount untuk membawa sisa belanja dan hasil refine. */
      const kgf = (x) =>
        (+x || 0).toLocaleString(LOC, { maximumFractionDigits: 2 });
      function haulHTML(d, pl) {
        const h = pl.haul;
        if (!h)
          return `<section class="card"><h2>${tx("Angkutan mount")}</h2><div class="meta">${tx("Isi")} <b>${tx("Kapasitas mount (kg)")}</b> ${tx("di atas untuk melihat berapa kali trip yang dibutuhkan, dan berapa target refine yang masih muat dalam jumlah trip yang Anda mau.")}</div></section>`;
        const L = [];
        L.push(
          `${tx("Bobot per buah: {0}", [esc(nm(d, pl.rawId))])} <b>${kgf(h.rawKg)}</b> ${tx("kg")}` +
            (pl.prevId
              ? ` · ${esc(nm(d, pl.prevId))} <b>${kgf(h.prevKg)}</b> ${tx("kg")}`
              : "") +
            ` ${tx("· hasil {0}", [esc(nm(d, pl.refId))])} <b>${kgf(h.refKg)}</b> ${tx("kg. Kapasitas satu trip (mount + karakter − perlengkapan)")} <b>${kgf(h.mountKg)}</b> ${tx("kg.")}`,
        );
        if (h.buyKg <= 0)
          L.push(
            tx("Tidak ada bahan yang perlu dibeli — semua sudah ada di stok."),
          );
        else
          L.push(
            `${tx("Sisa belanja")} <b>${tx("{0} kg", [kgf(h.buyKg)])}</b> → <b>${tx("{0} trip", [fmt(h.buyTrips)])}</b> ` +
              (h.fits
                ? `<span class="pos">${tx("(muat dalam {0} trip yang Anda rencanakan)", [fmt(h.trips)])}</span>`
                : `<span class="neg">${tx("(rencana Anda {0} trip — kurang {1} trip)", [fmt(h.trips), fmt(h.buyTrips - h.trips)])}</span>`),
          );
        let fit = "";
        if (h.maxCapped)
          L.push(
            `${tx("Dalam {0} trip, seluruh target berapa pun muat (stok sudah menutup kebutuhan).", [fmt(h.trips)])}`,
          );
        else if (h.maxTarget < 1)
          L.push(
            `<span class="neg">${tx("Dalam {0} trip, bahan untuk 1 hasil refine pun belum muat.", [fmt(h.trips)])}</span> ${tx("Tambah jumlah trip atau pakai mount yang lebih besar.")}`,
          );
        if (h.suggest > 0 && h.suggest !== pl.target) {
          const rawBuyKg = h.sugRaw * h.rawKg,
            prevBuyKg = h.sugPrev * h.prevKg;
          L.push(
            `${tx("Target terbesar yang bahannya muat dalam {0} trip:", [fmt(h.trips)])} <b>${fmt(h.suggest)}×</b> ${tx("(target sekarang {0}×).", [fmt(pl.target)])}`,
          );
          L.push(
            `${tx("Kalau pakai {0}×, beli:", [fmt(h.suggest)])} <b>${fmt(h.sugRaw)}</b> ${esc(nm(d, pl.rawId))} (${kgf(rawBuyKg)} ${tx("kg")})` +
              (pl.prevId
                ? ` + <b>${fmt(h.sugPrev)}</b> ${esc(nm(d, pl.prevId))} (${kgf(prevBuyKg)} ${tx("kg")})`
                : "") +
              ` = <b>${kgf(rawBuyKg + prevBuyKg)}</b> ${tx("kg")} ${tx("dari")} ${kgf(h.mountKg * h.trips)} ${tx("kg")}`,
          );
          fit = `<button class="plbtn" data-act="plan-fit" data-n="${h.suggest}">${tx("Pakai target {0}×", [fmt(h.suggest)])}</button>`;
        }
        L.push(
          `${tx("Hasil refine {0}× =", [fmt(pl.target)])} <b>${tx("{0} kg", [kgf(h.productKg)])}</b> ${tx("→ {0} trip untuk membawanya ke kota penjualan.", [fmt(h.productTrips)])}`,
        );
        L.push(
          '<span class="sub">' +
            tx(
              "Stok yang sudah Anda punya dianggap sudah ada di tangan. Yang dihitung hanya bobot — bila bahan dibeli di beberapa kota, tiap kota tetap perlu disinggahi.",
            ) +
            "</span>",
        );
        return `<section class="card"><h2>${tx("Angkutan mount · {0} trip belanja", [fmt(h.buyTrips)])}</h2><div class="meta">${L.join("<br>")}</div>${fit}</section>`;
      }
