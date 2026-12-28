      /* ---------- Stabilitas margin ---------- */
      const ST_BADGE = {
        stable: ["refine", tx("Stabil")],
        ok: ["up", tx("Cukup")],
        risky: ["raw", tx("Berisiko")],
        loss: ["loss", tx("Rugi")],
        data: ["none", tx("Data kurang")],
      };
      // Lencana stabilitas di tabel kalkulator: pengaturan yang sama dengan
      // kalkulator, jenis bahan mengikuti filter kalkulator; periode dan lama
      // kumpul mengikuti tab Stabilitas margin.
      const calcStabQS = () =>
        stabQS().replace(
          /^\?fam=[^&]*/,
          "?fam=" + encodeURIComponent(calcSet.fam || ""),
        );
      function stabBadge(d, f, r) {
        const st = d.stab;
        if (!st || !st.namesLoaded || !st.historyPoints) return "";
        const sf = (st.families || []).find((x) => x.id === f.id);
        const sr =
          sf &&
          (sf.rows || []).find(
            (x) => x.tier === r.tier && x.enchant === r.enchant,
          );
        if (!sr) return "";
        const b = ST_BADGE[sr.rating] || ST_BADGE.data;
        const text =
          sr.rating === "data"
            ? tx("Data history kurang")
            : "Margin " + b[1].toLowerCase();
        const tip =
          sr.rating === "data"
            ? tx(
                "Stabilitas margin: history belum cukup (buka grafik harga di game, lihat tab Stabilitas margin)",
              )
            : `${tx("Margin refine lalu jual, {0} hari terakhir: median {1}%, untung di {2}% hari", [st.days, spct(sr.median), pct1(sr.profPct)])}`;
        return `<small style="display:block"><span class="badge ${b[0]}" title="${esc(tip)}">${text}</span></small>`;
      }
      function stabQS() {
        const c = calcSet,
          e = (v) => encodeURIComponent(v === "" || v == null ? 0 : v);
        return (
          "?fam=" +
          stabSet.fam +
          "&days=" +
          stabSet.days +
          "&hold=" +
          e(stabSet.hold) +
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
          (c.sell === "instant" ? 1 : 0) +
          "&margin=" +
          e(c.margin)
        );
      }
      const dayLabel = (day) =>
        new Date(day * 86400000).toLocaleDateString(LOC, {
          day: "numeric",
          month: "short",
          timeZone: "UTC",
        });
      const mcls = (x) => (x > 0 ? "pos" : x < 0 ? "neg" : "sub");
      function miniSpark(series) {
        if (series.length < 2) return "";
        const W = 96,
          H = 26,
          ys = series.map((p) => p.margin),
          lo = Math.min(0, ...ys),
          hi = Math.max(0, ...ys),
          span = hi - lo || 1;
        const x = (i) => 2 + (i * (W - 4)) / (series.length - 1),
          y = (v) => 2 + ((hi - v) * (H - 4)) / span;
        const pts = series
          .map((p, i) => x(i).toFixed(1) + "," + y(p.margin).toFixed(1))
          .join(" ");
        const z = y(0).toFixed(1);
        return `<svg class="mini" viewBox="0 0 ${W} ${H}"><line x1="0" x2="${W}" y1="${z}" y2="${z}" stroke="currentColor" stroke-opacity=".3" stroke-dasharray="2 2"/><polyline fill="none" stroke="currentColor" stroke-width="1.6" points="${pts}"/></svg>`;
      }
      function stabRow(d, r) {
        const tl = "T" + r.tier + (r.enchant ? "." + r.enchant : "");
        const b = ST_BADGE[r.rating] || ST_BADGE.data;
        const badge = `<span class="badge ${b[0]}">${b[1]}</span>`;
        if (r.rating === "data") {
          const why = r.needItems.length
            ? tx("History belum cukup. Buka") +
              " <b>" +
              tx("grafik harga") +
              "</b> " +
              tx("(rentang terpanjang) di game untuk:") +
              " " +
              r.needItems.map((id) => esc(nm(d, id))).join(", ") +
              "."
            : `${tx("Hari yang harganya lengkap untuk ketiga item baru {0} (butuh minimal 5). Lengkapi history di kota yang sama.", [r.days])}`;
          return `<tr><td><b>${tl}</b></td><td colspan="8" class="why sub">${why}</td><td>${badge}</td></tr>`;
        }
        const route =
          tx("beli:") +
          " " +
          esc(r.rawCity) +
          (r.prevCity ? ", " + esc(r.prevCity) : "") +
          (" " + tx("· jual:") + " ") +
          esc(r.sellCity);
        const next =
          r.nextN > 0
            ? `${pct1(r.nextPct)}%<small class="sub" style="display:block">${tx("dari {0} pasang hari", [r.nextN])}</small>`
            : '<span class="sub">—</span>';
        const hold =
          d.hold >= 1 && r.holdN > 0
            ? `<span class="${r.holdPct >= 90 ? "pos" : r.holdPct >= 60 ? "stale" : "neg"}">${pct1(r.holdPct)}%</span><small class="sub" style="display:block">${tx("median {0}% · terburuk {1}% ({2}×)", [spct(r.holdMedian), spct(r.holdWorst), r.holdN])}</small>`
            : '<span class="sub">—</span>';
        const far = r.lastDiff >= 15;
        const last = `<span class="${mcls(r.last)}">${spct(r.last)}%</span><small class="${far ? "stale" : "sub"}" style="display:block">${tx("{0}{1}{2} dari median · {3}", [far ? "⚠ " : "", r.lastDiff >= 0 ? "+" : "−", pct1(Math.abs(r.lastDiff)), dayLabel(r.lastDay)])}</small>`;
        return `<tr><td><b>${tl}</b><small class="sub" style="display:block">${route}</small></td>
    <td><b class="${mcls(r.median)}">${spct(r.median)}%</b><small class="sub" style="display:block">${spct(r.min)}% … ${spct(r.max)}%</small></td>
    <td>${pct1(r.profPct)}%<small class="sub" style="display:block">${tx("{0} hari", [r.days])}</small></td>
    <td class="${mcls(r.weak)}">${spct(r.weak)}%</td>
    <td>${next}</td><td>${hold}</td><td>${last}</td>
    <td>${fmt(r.volume)}${r.lowVolume ? '<small class="stale" style="display:block">' + tx("⚠ tipis") + "</small>" : ""}</td>
    <td>${miniSpark(r.series)}</td><td>${badge}</td></tr>`;
      }
