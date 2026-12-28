      /* ---------- Kalkulator ---------- */
      const money = (n) => (n < 0 ? "−" : "") + fmt(Math.abs(n));
      const tierLabel = (r) =>
        "T" + r.tier + (r.enchant ? "." + r.enchant : "");
      function calcQS() {
        const c = calcSet;
        return (
          "?gather=" +
          c.gather +
          "&qty=" +
          encodeURIComponent(c.qty || 100) +
          "&ench=" +
          c.ench +
          "&rate=" +
          encodeURIComponent(c.rate || 0) +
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
          "&buyup=" +
          (c.buyup ? 1 : 0) +
          "&instant=" +
          (c.sell === "instant" ? 1 : 0) +
          "&src=" +
          (c.src || "both") +
          "&margin=" +
          encodeURIComponent(c.margin || 0) +
          (c.fam ? "&fam=" + c.fam : "")
        );
      }
      function planLimits(r) {
        return r.verdict === "up" && r.upOk ? r.upLimits : r.limits;
      }
      function limitSmall(p, lim) {
        if (!p || !lim) return "";
        if (lim.max <= 0)
          return (
            '<small class="neg">' +
            tx("tidak untung di harga berapa pun") +
            "</small>"
          );
        const cls =
          p.price <= lim.target ? "pos" : p.price <= lim.max ? "stale" : "neg";
        return `<small class="${cls}">${tx("{0}impas {1}", [lim.target > 0 ? tx("beli ≤") + " " + fmt(lim.target) + " · " : "", fmt(lim.max)])}</small>`;
      }
      /* Caerleon berisiko: bila kota terbaik pertama Caerleon, tampilkan kota terbaik kedua. */
      function altNote(p, buying) {
        if (!p || !p.alt) return "";
        const a = p.alt;
        const diff = p.price > 0 ? ((a.price - p.price) / p.price) * 100 : 0;
        const pct =
          (diff > 0 ? "+" : diff < 0 ? "−" : "") +
          Math.abs(diff).toFixed(1).replace(".", DEC) +
          "%";
        const worse = buying ? diff > 0 : diff < 0; // beli: lebih mahal = lebih buruk; jual: lebih murah = lebih buruk
        return {
          city: esc(a.city),
          price: fmt(a.price),
          pct,
          cls: worse ? "neg" : "pos",
          old: a.seenAt && Date.now() / 1000 - a.seenAt > 6 * 3600,
          ago: ago(a.seenAt),
          src: a.avg ? "≈ history" : a.count + " order",
          role: buying ? tx("beli") : tx("jual"),
        };
      }
      function altSmall(p, buying) {
        const a = altNote(p, buying);
        if (!a) return "";
        return `<small class="stale">${tx("⚠ {0} berisiko → alternatif {1} #2:", [esc(p.city), a.role])} <b>${a.city}</b> ${a.price} <span class="${a.cls}">(${a.pct})</span> · ${a.src} · ${a.ago}</small>`;
      }
      function altLine(p, buying) {
        const a = altNote(p, buying);
        if (!a) return "";
        return `<br><span class="stale">${tx("⚠ {0} berisiko — opsi {1} terbaik kedua:", [esc(p.city), a.role])} <b>${a.city}</b> <b>${a.price}</b> (${a.src}, ${a.ago}) <span class="${a.cls}">${tx("{0} dibanding {1}", [a.pct, esc(p.city)])}</span></span>`;
      }
      function priceCell(p, noData, lim, buying) {
        if (!p) return '<span class="sub">—</span>';
        const old = p.seenAt && Date.now() / 1000 - p.seenAt > 6 * 3600;
        const warn =
          (noData && noData.length
            ? `<small class="stale">${tx("⚠ {0} kota belum dicek", [noData.length])}</small>`
            : "") +
          (p.short > 0
            ? `<small class="neg">${tx("⚠ hanya {0}/{1} unit yang terbukti ada (order + history)", [fmt(p.units - p.short), fmt(p.units)])}</small>`
            : "") +
          (p.est > 0 && !p.avg
            ? `<small class="stale">${tx("≈ {0}/{1} unit diperkirakan dari history", [fmt(p.est), fmt(p.units)])}</small>`
            : "");
        const dn = depthNote(p) ? `<small>${depthNote(p)}</small>` : "";
        return `<span class="cell">${fmt(p.price)}<small class="${old ? "stale" : ""}">${esc(p.city)} · ${p.avg ? tx("≈ perkiraan history ·") + " " + p.count + " terjual" : p.count + " order"} · ${ago(p.seenAt)}</small>${altSmall(p, buying)}${histRange(p) ? "<small>" + histRange(p) + "</small>" : ""}${histBoth(p) ? '<small class="sub">' + histBoth(p) + "</small>" : ""}${dn}${limitSmall(p, lim)}${warn}</span>`;
      }
      function buyListLine(label, list, noData) {
        if (!list || !list.length) return "";
        const items = list
          .map(
            (q, i) =>
              `${i ? "" : "✔ "}${esc(q.city)} <b>${fmt(q.price)}</b> <span class="sub">(${q.avg ? "≈ history" + (q.hi ? tx(", 24 j") + " " + fmt(q.lo) + "–" + fmt(q.hi) : "") : q.count + " order"}${!q.avg && q.units > 1 && q.top !== q.price ? tx(", termurah") + " " + fmt(q.top) : ""}, ${ago(q.seenAt)})</span>${q.short > 0 ? ` <span class="neg">${tx("⚠ hanya {0}/{1} unit yang terbukti ada (order + history)", [fmt(q.units - q.short), fmt(q.units)])}</span>` : ""}${histBoth(q) ? ` <span class="sub">[${histBoth(q)}]</span>` : ""}${q.est > 0 && !q.avg ? ` <span class="stale">${tx("≈ {0}/{1} unit dari history", [fmt(q.est), fmt(q.units)])}</span>` : ""}`,
          )
          .join(" · ");
        const warn =
          noData && noData.length
            ? `<br><span class="stale">${tx("⚠ Belum ada data harga jual di: {0} — cek dulu di Market sebelum membeli, mungkin ada yang lebih murah.", [noData.map(esc).join(", ")])}</span>`
            : "";
        return `${tx("{0} — harga rata-rata untuk {1} unit, kota yang bisa memenuhi jumlahnya didahulukan: {2}{3}", [label, fmt(list[0].units), items, warn])}`;
      }
      function nm(d, id) {
        return (d.names && d.names[id]) || id;
      }
      function verdictBadge(v, r) {
        const t =
          {
            refine: tx("Refine, jual"),
            up: tx("Refine → naik T") + (r ? r.upTier : ""),
            raw: tx("Jual mentah"),
            loss: tx("Rugi"),
            none: "—",
          }[v] || v;
        return `<span class="badge ${esc(v)}">${t}</span>`;
      }
      function upCell(r) {
        if (!r.upAvail) return '<span class="sub">—</span>';
        if (!r.upOk)
          return `<span class="sub">${tx("butuh order T{0}", [r.upTier])}</span>`;
        return `<span class="cell">${fmt(r.upTotal)}<small>${tx("jadi T{0} · butuh ± {1} mentah T{2}", [r.upTier, fmt(r.upRawNeed), r.upTier])}</small></span>`;
      }
      function upGainCell(r) {
        if (!r.upAvail || !r.upOk) return '<span class="sub">—</span>';
        const vs = r.upVsRefine;
        return `<span class="${r.upGain > 0 ? "pos" : "neg"}">${money(r.upGain)}</span><small class="sub" style="display:block">${r.upMarginPct}% · <span class="${vs > 0 ? "pos" : "neg"}">${vs > 0 ? "+" : "−"}${fmt(Math.abs(vs))}</span> ${tx("vs jual refined")}</small>${r.upEstimated ? '<small class="stale" style="display:block">' + tx("≈ sebagian dari history") + "</small>" : ""}`;
      }
      function limitLines(d, r) {
        const pr = d.params,
          L = planLimits(r),
          up = r.verdict === "up" && r.upOk;
        const plan = up
          ? tx("refine lalu naik ke T") + r.upTier
          : tx("refine lalu jual");
        const word = pr.gather ? tx("selisih") : tx("untung");
        const one = (name, cur, max, tgt) => {
          if (!cur) return "";
          if (max <= 0)
            return `<b>${tx("Batas beli {0}", [esc(name)])}</b> (${plan}): <span class="neg">${tx("tidak bisa {0} positif di harga berapa pun", [word])}</span> ${tx("— harga jual hasilnya terlalu rendah dibanding bahan lain.")}`;
          const cls =
            cur.price <= tgt ? "pos" : cur.price <= max ? "stale" : "neg";
          const verdict =
            cur.price <= tgt
              ? tx("✔ aman")
              : cur.price <= max
                ? tx("⚠ masih") + " " + word + tx(", tipis")
                : tx("✗ di atas impas");
          return (
            `<b>${tx("Batas beli {0}", [esc(name)])}</b> (${plan}): ` +
            (tgt > 0
              ? `${tx("{0} ≥ {1}% bila beli ≤", [word, r.margin])} <b>${fmt(tgt)}</b> · `
              : `${tx("target {0}% tidak tercapai di harga berapa pun ·", [r.margin])} `) +
            `${tx("impas di")} <b>${fmt(max)}</b>${tx(". Termurah sekarang")} <span class="${cls}">${fmt(cur.price)}</span> ${tx("di {0} → {1}{2}", [esc(cur.city), verdict, shortNote(cur)])}`
          );
        };
        return [
          pr.gather ? "" : one(nm(d, r.rawId), r.rawBuy, L.rawMax, L.rawTarget),
          r.prevId
            ? one(nm(d, r.prevId), r.prevBuy, L.prevMax, L.prevTarget)
            : "",
        ];
      }
      function upDetail(d, r) {
        if (!r.upAvail) return [];
        const pr = d.params,
          T = r.upTier;
        const upBuy = !pr.gather || pr.buyup; // mentah T(n+1) dibeli, bukan dihargai biaya peluang
        if (!r.upOk)
          return [
            `<b>${tx("Opsi naik ke T{0}", [T])}</b>${tx(": butuh order")} ` +
              r.upMissing.map((m) => needText(d, m)).join(", "),
          ];
        const better = r.upPerRefined > r.revenue;
        return [
          `<b>${tx("Opsi 3 — refine lalu naik ke T{0}", [T])}</b>${tx(": 1 craft {0} =", [esc(nm(d, r.upRefId))])} <b>${r.upRecipe.raw}× ${esc(nm(d, r.upRawId))}</b> + <b>1× ${esc(nm(d, r.refId))}</b> ${tx("(hasil refine Anda sendiri, tidak dibeli)")}`,
          `${tx("{0} refined T{1} → ± {2} craft T{3}, memakai ± {4}× {5}", [fmt(r.crafts), r.tier, fmt(r.upCrafts), T, fmt(r.upRawNeed), esc(nm(d, r.upRawId))])}` +
            (upBuy
              ? " " + tx("(dibeli)")
              : " " +
                tx(
                  "(dihargai harga jual terbaiknya setelah pajak, sebagai biaya peluang)",
                )),
          priceLine(
            tx("Mentah T") +
              T +
              (upBuy
                ? " " + tx("(dibeli termurah, tanpa pajak)")
                : " " + tx("(dijual terbaik)")),
            r.upRawQuote,
            upBuy,
          ),
          priceLine(
            "Refined T" +
              T +
              (" " + tx("(dijual,") + " ") +
              (pr.instant
                ? tx("order beli tertinggi")
                : tx("order jual terendah")) +
              (" " + tx("terbaik)")),
            r.upRefSell,
            false,
          ),
          `${tx("Biaya station T{0} {1} / craft · pendapatan bersih per refined T{2} {3}", [T, fmt(r.upFee), T, fmt(r.upRevenue)])}`,
          `${tx("1 refined T{0} dipakai sebagai bahan bernilai", [r.tier])} <b>${fmt(r.upPerRefined)}</b> ${tx("vs dijual langsung")} <b>${fmt(r.revenue)}</b> → <span class="${better ? "pos" : "neg"}">${better ? tx("lebih baik dipakai naik tier") : tx("lebih baik dijual sebagai refined")}</span> ${tx("({0} per refined)", [money(r.upPerRefined - r.revenue)])}`,
          `${tx("Total untuk {0} mentah: naik tier", [fmt(pr.qty)])} <b>${fmt(r.upTotal)}</b> ${tx("· jual refined")} <b>${fmt(r.refineTotal)}</b> · ${pr.gather ? tx("jual mentah") : tx("biaya beli")} <b>${fmt(r.baseline)}</b>`,
          upBuy ? nextRawLimit(r, T) : "",
        ];
      }
      /* Batas harga beli mentah T(n+1): di atas itu naik tier tidak lagi mengalahkan jual mentah / jual refined. */
      function nextRawLimit(r, T) {
        const L = r.upLimits || {},
          cur = r.upRawQuote;
        if (!cur) return "";
        const name = tx("mentah T") + T;
        if (L.nextRawMax <= 0)
          return `<b>${tx("Batas beli {0}", [name])}</b> ${tx("(naik tier):")} <span class="neg">${tx("naik tier tidak menang di harga berapa pun")}</span> ${tx("— jual mentah atau jual refined lebih baik.")}`;
        const cls =
          cur.price <= L.nextRawTarget
            ? "pos"
            : cur.price <= L.nextRawMax
              ? "stale"
              : "neg";
        const verdict =
          cur.price <= L.nextRawTarget
            ? tx("✔ aman")
            : cur.price <= L.nextRawMax
              ? tx("⚠ masih menang, tipis")
              : tx("✗ di atas batas");
        const room =
          L.nextRawMax > 0
            ? " " +
              tx("(ruang naik harga") +
              " " +
              ((L.nextRawMax / cur.price - 1) * 100)
                .toFixed(1)
                .replace(".", DEC) +
              "%)"
            : "";
        return (
          `<b>${tx("Batas beli {0}", [name])}</b> ${tx("(naik tier):")} ` +
          (L.nextRawTarget > 0
            ? `${tx("masih untung ≥ {0}% bila beli ≤", [r.margin])} <b>${fmt(L.nextRawTarget)}</b> · `
            : `${tx("target {0}% tidak tercapai di harga berapa pun ·", [r.margin])} `) +
          `${tx("batas")} <b>${fmt(L.nextRawMax)}</b>${tx("{0}. Termurah sekarang", [room])} <span class="${cls}">${fmt(cur.price)}</span> ${tx("di {0} → {1}{2}", [esc(cur.city), verdict, shortNote(cur)])}`
        );
      }
      // pasar tidak punya cukup unit: harga di atas sudah memakai order terakhir untuk sisanya
      function shortNote(q) {
        return q && q.short > 0
          ? ` · <span class="neg">${tx("⚠ pasar hanya punya {0} dari {1} unit", [fmt(q.units - q.short), fmt(q.units)])}</span>`
          : "";
      }
      function shortBanner(d) {
        const pl = d.plan;
        if (!pl) return "";
        const l = [pl.raw, pl.prev]
          .filter((x) => x && x.id && x.short > 0)
          .map(
            (x) =>
              `${tx("{0}: kurang {1} dari {2} unit", [esc(nm(d, x.id)), fmt(x.short), fmt(x.remaining)])}`,
          );
        if (!l.length) return "";
        return `<div class="banner">${tx("⚠ Pasar tidak punya cukup bahan untuk rencana ini ({0}). Biaya dan untung di bawah terlalu optimis, karena unit yang kurang dihitung seharga order terakhir yang terbaca. Kurangi target atau cari bahan di kota lain.", [l.join("; ")])}</div>`;
      }
      function histBoth(p) {
        if (!p || p.avg || !p.hist) return "";
        const x = p.hist;
        return (
          `${tx("history: {0}", [fmt(x.price)])}` +
          (x.hi ? ` ${tx("· 24 j {0}–{1}", [fmt(x.lo), fmt(x.hi)])}` : "") +
          (x.mean ? ` ${tx("· rata-rata {0}", [fmt(x.mean)])}` : "") +
          ` ${tx("· {0} terjual · {1}", [fmt(x.count), ago(x.seenAt)])}`
        );
      }
      function histRange(p) {
        if (!p || !p.avg || !p.hi) return "";
        return (
          `${tx("24 j: {0}–{1} · rata-rata {2}", [fmt(p.lo), fmt(p.hi), fmt(p.mean)])}` +
          (p.latest ? ` ${tx("· titik terbaru {0}", [fmt(p.latest)])}` : "")
        );
      }
      function depthNote(p) {
        if (!p || p.avg || !(p.units > 1)) return "";
        const top =
          p.top && p.top !== p.price
            ? ` ${tx("(order termurah {0})", [fmt(p.top)])}`
            : "";
        return `${tx("rata-rata untuk {0} unit{1}", [fmt(p.units), top])}`;
      }
      function shortWarn(p) {
        if (!p) return "";
        if (p.short > 0)
          return `${tx("⚠ order yang terbaca hanya {0} dari {1} unit (game hanya membuka order Anda sendiri) dan kota ini belum punya history — sisanya dihitung di harga order terburuk, biaya nyata bisa berbeda. Buka grafik harga item ini di Market agar history terisi.", [fmt(p.units - p.short), fmt(p.units)])}`;
        if (p.est > 0 && !p.avg)
          return `${tx("≈ {0} dari {1} unit dihitung dari perkiraan history, karena game hanya membuka order Anda sendiri.", [fmt(p.est), fmt(p.units)])}`;
        return "";
      }
      function priceLine(label, p, buying) {
        if (!p) return "";
        const dn = depthNote(p),
          sw = shortWarn(p);
        return (
          `${label}: <b>${fmt(p.price)}</b>${tx("{0} di {1} ({2}, {3})", [dn ? " " + dn : "", esc(p.city), p.avg ? tx("perkiraan dari history,") + " " + p.count + " terjual" : p.count + " order", ago(p.seenAt)])}` +
          (histRange(p) ? ` <span class="sub">[${histRange(p)}]</span>` : "") +
          (histBoth(p) ? `<br><span class="sub">${histBoth(p)}</span>` : "") +
          (sw ? `<br><span class="neg">${sw}</span>` : "") +
          altLine(p, buying)
        );
      }
      function needText(d, m) {
        return (
          esc(nm(d, m.id)) +
          " (" +
          (m.need === "request" ? tx("order beli") : tx("order jual")) +
          ")"
        );
      }
      function detailHTML(d, f, r) {
        const pr = d.params,
          keep = 1 - r.rrr,
          sell = (pr.premium ? 4 : 8) + (pr.instant ? 0 : 2.5);
        const raw = pr.gather ? r.rawSell : r.rawBuy;
        const lines = [
          `${tx("Resep 1 craft:")} <b>${r.recipe.raw}× ${esc(nm(d, r.rawId))}</b>` +
            (r.recipe.prev ? ` + <b>1× ${esc(nm(d, r.prevId))}</b>` : "") +
            ` → 1× ${esc(nm(d, r.refId))}`,
          `${tx("Return rate {0}% → bahan benar-benar terpakai {1}% dari resep. Dengan {2} mentah bisa ± {3} craft.", [(r.rrr * 100).toFixed(1), (keep * 100).toFixed(1), fmt(d.params.qty), fmt(r.crafts)])}`,
          priceLine(
            pr.gather
              ? tx("Mentah (dijual,") +
                  " " +
                  (pr.instant
                    ? tx("order beli tertinggi")
                    : tx("order jual terendah")) +
                  (" " + tx("terbaik)"))
              : tx("Mentah (dibeli, order jual termurah)"),
            raw,
            !pr.gather,
          ),
          priceLine(
            tx("Refined (dijual,") +
              " " +
              (pr.instant
                ? tx("order beli tertinggi")
                : tx("order jual terendah")) +
              (" " + tx("terbaik)")),
            r.refSell,
            false,
          ),
          priceLine(
            tx("Refined tier bawah (dibeli, order jual termurah)"),
            r.prevBuy,
            true,
          ),
          pr.gather
            ? ""
            : buyListLine(
                tx("Perbandingan kota — beli") + " " + esc(nm(d, r.rawId)),
                r.rawBuyList,
                r.rawNoData,
              ),
          r.prevId
            ? buyListLine(
                tx("Perbandingan kota — beli") + " " + esc(nm(d, r.prevId)),
                r.prevBuyList,
                r.prevNoData,
              )
            : "",
          `${tx("Biaya station {0} / craft · pendapatan bersih per refined {1} (setelah {2}% pajak/setup) · biaya bahan+station {3} / craft", [fmt(r.fee), fmt(r.revenue), sell, fmt(r.cost)])}`,
          `${tx("Untung per craft {0} = {1} − {2}", [money(r.perCraft), fmt(r.revenue), fmt(r.cost)])}`,
        ]
          .concat(upDetail(d, r), limitLines(d, r))
          .filter(Boolean);
        return lines.map((l) => `<div>${l}</div>`).join("");
      }
      function rowHTML(d, f, r, key, tag) {
        const pr = d.params;
        const open = calcOpen.has(key);
        const rawP = pr.gather ? r.rawSell : r.rawBuy;
        const tagHTML = tag
          ? `<small class="${tag === "history" ? "stale" : "pos"}" style="display:block">${tag}</small>`
          : "";
        const cls = tag === "history" ? "data hrow" : "data";
        let tr;
        if (r.verdict === "none") {
          const what =
            tag === "history"
              ? tx("Belum ada history (buka grafik harga item di Market):") +
                " "
              : tx("Butuh order:") + " ";
          tr = `<tr class="${cls}" data-key="${key}"><td><b>${tierLabel(r)}</b>${tagHTML}</td><td colspan="9" class="miss">${what}${r.missing.map((m) => needText(d, m)).join(", ")}</td></tr>`;
        } else {
          const gcls = r.gain > 0 ? "pos" : "neg";
          tr = `<tr class="${cls}" data-key="${key}"><td><b>${tierLabel(r)}</b>${tagHTML}<small style="display:block">${verdictBadge(r.verdict, r)}</small>${tag === "history" ? "" : stabBadge(d, f, r)}</td>
      <td>${priceCell(rawP, pr.gather ? null : r.rawNoData, pr.gather ? null : { max: planLimits(r).rawMax, target: planLimits(r).rawTarget }, !pr.gather)}</td><td>${priceCell(r.refSell, null, null, false)}</td><td>${r.prevId ? priceCell(r.prevBuy, r.prevNoData, { max: planLimits(r).prevMax, target: planLimits(r).prevTarget }, true) : '<span class="sub">—</span>'}</td>
      <td class="${r.perCraft > 0 ? "pos" : "neg"}">${money(r.perCraft)}</td>
      <td>${pr.gather ? fmt(r.sellRawTotal) : '<span class="sub">—</span>'}</td><td>${fmt(r.refineTotal)}</td>
      <td class="${gcls}">${money(r.gain)}<small class="sub" style="display:block">${r.marginPct}%</small></td>
      <td>${upCell(r)}</td><td>${upGainCell(r)}</td></tr>`;
        }
        return (
          tr +
          (open
            ? `<tr class="det"><td colspan="10">${r.verdict === "none" ? tx("Yang masih dibutuhkan (buka di Market, kota mana saja):") + " " + r.missing.map((m) => needText(d, m) + " [" + esc(m.id) + "]").join(", ") : detailHTML(d, f, r)}</td></tr>`
            : "")
        );
      }
      function bestAlt(b) {
        if (!b || !b.refAltCity) return "";
        return ` <span class="stale">${tx("— {0} berisiko, alternatif jual terbaik kedua:", [esc(b.refCity)])} <b>${esc(b.refAltCity)}</b> ${fmt(b.refAltPrice)}</span>`;
      }
      function calcHTML(d) {
        const pr = d.params;
        const hist = !!d.histFamilies; // src = both: a history line under each order line
        let out = "";
        if (hist) {
          const o = d.best,
            hb = d.histBest;
          const line = (n, b) =>
            b
              ? `${n}: <b>${esc(b.name)} T${b.tier}${b.enchant ? "." + b.enchant : ""}${b.plan === "up" ? " " + tx("→ naik T") + b.upTier : ""}</b> <span class="pos">${money(b.gain)}</span> ${tx("(jual di {0}{1})", [esc(b.refCity), bestAlt(b)])}`
              : `${tx("{0}: belum ada yang untung / data belum lengkap", [n])}`;
          out += `<section class="card sumcard${o || hb ? "" : " warn"}"><h2>${tx("Paling untung untuk {0} bahan mentah", [fmt(pr.qty)])}</h2><div class="meta">${line(tx("Dari order"), o)}<br>${line(tx("Dari history"), hb)}</div></section>`;
        } else if (d.best) {
          const up = d.best.plan === "up";
          const tl =
            "T" + d.best.tier + (d.best.enchant ? "." + d.best.enchant : "");
          out += `<section class="card sumcard"><h2>${tx("Paling untung sekarang: {0} {1}{2}", [esc(d.best.name), tl, up ? " " + tx("→ naik ke T") + d.best.upTier : ""])}</h2>
      <div class="meta">${up ? "Refine " + tl + (" " + tx("lalu pakai untuk membuat T")) + d.best.upTier + (pr.gather ? tx(", lebih untung daripada jual mentah") : tx(", untung bersih")) : pr.gather ? tx("Refine lebih untung daripada jual mentah") : tx("Untung bersih")} <span class="pos">${money(d.best.gain)}</span> ${tx("untuk {0} bahan mentah — jual hasilnya di", [fmt(pr.qty)])} <b>${esc(d.best.refCity)}</b>${bestAlt(d.best)}.</div></section>`;
        } else if (d.priced === 0) {
          out += `<section class="card sumcard warn"><h2>${tx("Belum ada order tertangkap")}</h2><div class="meta">${tx("Keliling kota dan cari item bahan mentah serta hasil refine-nya di Market. Setiap daftar order yang tampil langsung masuk ke tabel di bawah.")}</div></section>`;
        } else {
          out += `<section class="card sumcard warn"><h2>${pr.gather ? tx("Belum ada tier yang lebih untung di-refine") : tx("Belum ada tier yang untung")}</h2><div class="meta">${tx('{0} — atau datanya belum lengkap (lihat kolom "Butuh order").', [pr.gather ? tx("Dari harga yang sudah tertangkap, jual mentah langsung lebih baik") : tx("Dari harga yang sudah tertangkap, refine merugi")])}</div></section>`;
        }
        const empty = [];
        for (const f of d.families) {
          if (f.note) {
            out += `<section class="card"><h2>${esc(f.name)}</h2><div class="meta">${esc(f.note)}</div></section>`;
            continue;
          }
          const any = f.rows.some(
            (r) => r.verdict !== "none" || r.rawSell || r.refSell || r.prevBuy,
          );
          if (!any) {
            empty.push(f.name);
            continue;
          }
          const hf = hist
            ? (d.histFamilies || []).find((x) => x.id === f.id)
            : null;
          const rows = f.rows
            .map((r, i) => {
              const hr = hf && hf.rows ? hf.rows[i] : null;
              return (
                rowHTML(
                  d,
                  f,
                  r,
                  f.id + "-" + r.tier + (hist ? "-o" : ""),
                  hist ? "order" : "",
                ) +
                (hist && hr
                  ? rowHTML(d, hf, hr, f.id + "-" + r.tier + "-h", "history")
                  : "")
              );
            })
            .join("");
          out += `<section class="card"><h2>${esc(f.name)}</h2>
      <div class="meta">${tx("Kota bonus: {0} · return rate yang dipakai {1}% · jual: {2}{3}", [esc(f.bonusCity), (f.rrr * 100).toFixed(1), pr.instant ? tx("instan ke order beli tertinggi") : tx("sell order di harga order jual terendah"), pr.avoid ? ' · <span class="stale">' + tx("tanpa Caerleon") + "</span>" : ""])}</div>
      <div class="tw"><table class="ct"><tr><th>${tx("Tier")}</th><th>${pr.gather ? tx("Mentah (jual terbaik)") : tx("Mentah (beli termurah)")}</th><th>${tx("Refined (jual terbaik)")}</th><th>${tx("Refined tier bawah (beli)")}</th>
      <th>${tx("Untung / craft")}</th><th>${pr.gather ? tx("Jual mentah") : "—"} (${fmt(pr.qty)})</th><th>${tx("Refine ({0})", [fmt(pr.qty)])}</th><th>${pr.gather ? tx("Selisih refine") : tx("Untung")}</th><th>${tx("Refine → naik tier ({0})", [fmt(pr.qty)])}</th><th>${pr.gather ? tx("Selisih naik tier") : tx("Untung naik tier")}</th></tr>${rows}</table></div></section>`;
        }
        if (empty.length)
          out += `<div class="hint">${tx("Belum ada data: {0}.", [empty.map(esc).join(", ")])}</div>`;
        return out;
      }

