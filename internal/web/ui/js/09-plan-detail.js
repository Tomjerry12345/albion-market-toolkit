      /* Harga sekarang dibanding harga acuan yang dikunci. */
      function planNow(pl) {
        return {
          raw: pl.raw.buy ? pl.raw.buy.top : 0,
          prev: pl.prev.buy ? pl.prev.buy.top : 0,
          ref: pl.refSell ? pl.refSell.price : 0,
        };
      }
      function driftHTML(d, pl) {
        const ref = planSet.ref;
        const lock = `<button class="plbtn" data-act="plan-lock">${tx("📌 {0} harga sekarang sebagai acuan", [ref ? tx("Kunci ulang") : tx("Kunci")])}</button>`;
        const clear = ref
          ? '<button class="plbtn" data-act="plan-clear">' +
            tx("Hapus acuan") +
            "</button>"
          : "";
        let body;
        if (!ref) {
          body = tx(
            "Kunci harga hari ini sebagai acuan. Hari berikutnya Anda langsung melihat berapa persen harga bahan dan hasil refine bergeser sejak rencana dibuat.",
          );
        } else if (ref.sig !== planSig()) {
          body = tx(
            "Acuan yang tersimpan milik rencana lain (jenis/tier/enchant berbeda). Kunci ulang untuk rencana ini.",
          );
        } else {
          const now = planNow(pl);
          const line = (label, a, b, buying) => {
            if (!a || !b) return "";
            const ch = ((b - a) / a) * 100,
              bad = buying ? ch > 0 : ch < 0;
            const cls = Math.abs(ch) < 0.05 ? "sub" : bad ? "neg" : "pos";
            return `<tr><td>${label}</td><td>${fmt(a)}</td><td>${fmt(b)}</td><td class="${cls}">${ch > 0 ? "+" : ch < 0 ? "−" : ""}${pct1(Math.abs(ch))}%</td></tr>`;
          };
          const rows =
            line(
              esc(nm(d, pl.rawId)) +
                (' <small class="sub">' + tx("(beli termurah)") + "</small>"),
              ref.raw,
              now.raw,
              true,
            ) +
            (pl.prevId
              ? line(
                  esc(nm(d, pl.prevId)) +
                    (' <small class="sub">' +
                      tx("(beli termurah)") +
                      "</small>"),
                  ref.prev,
                  now.prev,
                  true,
                )
              : "") +
            line(
              esc(nm(d, pl.refId)) +
                (' <small class="sub">' + tx("(harga jual)") + "</small>"),
              ref.ref,
              now.ref,
              false,
            );
          body =
            `${tx("Dikunci {0}.", [ago(ref.at)])}` +
            (rows
              ? `<table style="margin-top:6px;max-width:560px"><tr><th>${tx("Item")}</th><th>${tx("Acuan")}</th><th>${tx("Sekarang")}</th><th>${tx("Geser")}</th></tr>${rows}</table>` +
                ('<div class="sub" style="margin-top:4px">' +
                  tx(
                    "Merah = bergeser merugikan Anda (bahan naik / hasil turun), hijau = menguntungkan. Bahan yang sudah lengkap tidak ditampilkan.",
                  ) +
                  "</div>")
              : " " + tx("Belum ada harga yang bisa dibandingkan."));
        }
        return `<section class="card"><h2>${tx("Pergeseran harga sejak rencana dibuat")}</h2><div class="meta" style="margin-top:6px">${body}</div>${lock}${clear}</section>`;
      }
      /* ---- daftar rencana ---- */
      const FAM_REF = {
        wood: tx("Papan"),
        ore: tx("Batang logam"),
        fiber: tx("Kain"),
        hide: tx("Kulit"),
        rock: tx("Balok batu"),
      };
      const planLabel = (p) =>
        (p.name || "").trim() ||
        (FAM_REF[p.fam] || p.fam) +
          " T" +
          p.tier +
          (p.ench && p.ench !== "0" ? "." + p.ench : "") +
          " ×" +
          fmt(+p.target || 1);
      const PL_VERDICT = {
        go: ["refine", tx("Lanjut")],
        thin: ["raw", tx("Tipis")],
        stop: ["loss", tx("Berhenti")],
        none: ["none", tx("Data kurang")],
      };
      const ovCache = {}; // id rencana → {at, d}: hasil /api/plan terakhir
      let delArm = null; // {id, until}: hapus menunggu klik kedua
      function buyState(pl) {
        const st = [pl.raw, pl.prev]
          .filter((x) => x.id && x.remaining > 0)
          .map((x) => x.status);
        if (!st.length) return '<span class="sub">' + tx("lengkap") + "</span>";
        if (st.includes("over") || st.includes("nolimit"))
          return '<span class="neg">' + tx("✗ di atas impas") + "</span>";
        if (st.includes("noprice"))
          return '<span class="stale">' + tx("belum ada harga") + "</span>";
        if (st.includes("short"))
          return '<span class="neg">' + tx("⚠ pasar kurang") + "</span>";
        if (st.includes("thin"))
          return '<span class="stale">' + tx("⚠ tipis") + "</span>";
        if (st.includes("safe"))
          return '<span class="pos">' + tx("✔ di bawah batas") + "</span>";
        return '<span class="sub">—</span>';
      }
      function ovRow(p) {
        const e = ovCache[p.id],
          d = e && e.d,
          open = p.id === planSet.id;
        let cells;
        if (!d)
          cells = '<td colspan="5" class="sub">' + tx("menghitung…") + "</td>";
        else if (d.error)
          cells = `<td colspan="5" class="neg">${esc(PLAN_ERR[d.error] || d.error)}</td>`;
        else {
          const pl = d.plan,
            v = PL_VERDICT[pl.verdict];
          const rem = pl.complete
            ? '<span class="sub">' + tx("lengkap") + "</span>"
            : [pl.raw, pl.prev]
                .filter((x) => x.id && x.remaining > 0)
                .map((x) => fmt(x.remaining) + "× " + esc(nm(d, x.id)))
                .join(" + ");
          cells = `<td>${rem}</td><td>${buyState(pl)}</td>${realCell(pl, p)}<td class="${pl.verdict === "none" ? "sub" : mcls(pl.profit)}">${pl.verdict === "none" ? "—" : money(pl.profit)}</td><td><span class="badge ${v[0]}">${v[1]}</span></td>`;
        }
        const armed = delArm && delArm.id === p.id && Date.now() < delArm.until;
        const acts =
          (open
            ? '<span class="sub">' + tx("dibuka") + "</span> "
            : `<button class="plbtn" data-act="plan-open" data-id="${p.id}">${tx("Buka")}</button>`) +
          `<button class="plbtn" data-act="plan-dup" data-id="${p.id}">${tx("Duplikat")}</button>` +
          `<button class="plbtn${armed ? " danger" : ""}" data-act="plan-del" data-id="${p.id}">${armed ? tx("Yakin hapus?") : tx("Hapus")}</button>`;
        return `<tr class="${open ? "open" : ""}"><td><b>${esc(planLabel(p))}</b></td>${cells}<td style="white-space:nowrap">${acts}</td></tr>`;
      }
      // Modal and profit of a plan: recorded cost where there is one, today's
      // cheapest price for what is still to buy. The tag says which it is.
      function realCell(pl, p) {
        if (pl.verdict === "none") return '<td class="sub">—</td>';
        const sides = [pl.raw, pl.prev].filter((x) => x.id);
        const modal = pl.buyTotal + (pl.boughtTotal || 0) + sides.reduce((n, x) => n + (x.used > 0 ? x.basis || x.exit : 0), 0);
        const gain = pl.revenueTotal - pl.feeTotal - modal;
        const owned = sides.some((x) => x.used > 0) || pl.bought > 0;
        const unpriced = sides.some((x) => x.used > 0 && !x.basis) || (pl.bought > 0 && !(+p.boughtCost > 0));
        const tag = !owned ? "simulasi" : unpriced ? "perkiraan" : pl.complete ? "asli" : "sebagian simulasi";
        return `<td><span class="${mcls(gain)}">${money(gain)}</span> <span class="sub">(${tx(tag)})</span><small class="sub" style="display:block">${tx("Modal")} ${fmt(modal)}</small></td>`;
      }
      function plansHTML() {
        return `<section class="card"><h2>${tx("Rencana tersimpan ({0})", [plans.length])}</h2>
    <div class="tw"><table class="ct pv"><tr><th>${tx("Rencana")}</th><th>${tx("Sisa beli")}</th><th>${tx("Harga sekarang")}</th><th>${tx("Untung asli")}</th><th>${tx("Tambahan dari refine")}</th><th>${tx("Keputusan")}</th><th></th></tr>${plans.map(ovRow).join("")}</table></div>
    <button class="plbtn" data-act="plan-new">${tx("➕ Rencana baru")}</button>
    <div class="meta" style="margin-top:6px">${tx("Tiap rencana tersimpan sendiri di browser ini — membuat rencana baru tidak menimpa yang lama. Setelah semua hasilnya laku, hapus rencananya. Form di atas mengedit rencana yang sedang")} <b>${tx("dibuka")}</b>.</div></section>`;
      }
      async function refreshOverview() {
        const now = Date.now();
        for (const id of Object.keys(ovCache))
          if (!plans.some((x) => x.id === id)) delete ovCache[id];
        const stale = plans.filter(
          (x) =>
            x.id !== planSet.id &&
            (!ovCache[x.id] || now - ovCache[x.id].at > 30000),
        );
        await Promise.all(
          stale.map(async (x) => {
            try {
              ovCache[x.id] = {
                at: Date.now(),
                d: await api("/api/plan" + planQSFor(x)),
              };
            } catch (e) {
              ovCache[x.id] = {
                at: Date.now(),
                d: { error: tx("gagal memuat") },
              };
            }
          }),
        );
      }
      function openPlan(id) {
        const x = plans.find((y) => y.id === id);
        if (!x) return;
        planSet = x;
        lastPlan = null;
        syncPlanUI();
      }
      function removePlan(id) {
        const i = plans.findIndex((y) => y.id === id);
        if (i < 0) return;
        plans.splice(i, 1);
        delete ovCache[id];
        if (!plans.length) plans.push(newPlan());
        if (planSet.id === id)
          openPlan(plans[Math.min(i, plans.length - 1)].id);
      }
      function salesHTML(d) {
        const sl = d.sales;
        if (!sl || !sl.length || !d.plan) return "";
        const pl = d.plan,
          name = nm(d, pl.refId);
        const rows = sl
          .map((c) => {
            const price = `${fmt(c.price)}${c.avg ? " " + tx("(history)") : ""}${c.short > 0 ? `<br><small class="stale">${tx("⚠ order hanya cukup untuk {0} dari {1}", [fmt(pl.target - c.short), fmt(pl.target)])}</small>` : ""}<br><small class="sub">${ago(c.seenAt)}</small>`;
            let vol =
              '<span class="none">' + tx("belum ada history") + "</span>";
            if (c.hasVolume) {
              vol = `<b>${fmt(c.perDay)}</b> ${tx("/ hari")}<br><small class="sub">${tx("median {0} hari{1}", [fmt(c.volDays), c.volAgeDays > 3 ? ` · <span class="stale">${tx("data {0} hari lalu", [fmt(c.volAgeDays)])}</span>` : ""])}</small>`;
              if (c.perDay > 0 && pl.target > c.perDay)
                vol += `<br><small class="stale">${tx("target ≈ {0} hari penjualan", [c.sellDays])}</small>`;
              else if (c.perDay === 0)
                vol += `<br><small class="stale">${tx("hampir tak ada yang terjual")}</small>`;
            }
            const gain = c.profitOk
              ? `<b class="${c.profit >= 0 ? "pos" : "neg"}">${money(c.profit)}</b><br><small class="sub">${tx("{0}% dari modal", [spct(c.marginPct)])}</small>`
              : '<span class="none">—</span>';
            let rl = '<span class="none">—</span>';
            if (c.floorOk)
              rl = `<b>${fmt(c.floorPrice)}</b><br><small class="${c.floorRoomPct < 0 ? "stale" : "sub"}">${c.floorRoomPct < 0 ? tx("harga sekarang sudah di bawahnya") : tx("masih bisa turun") + " " + spct(c.floorRoomPct) + "%"}</small>`;
            return `<tr><td>${esc(c.city)}${c.chosen ? ' <span class="badge refine">' + tx("dipakai rencana") + "</span>" : ""}</td><td>${price}</td><td>${vol}</td><td>${gain}</td><td>${rl}</td></tr>`;
          })
          .join("");
        return `<section class="card"><h2>${tx("Jual {0} di kota mana (harga tertinggi dulu)", [esc(name)])}</h2><div class="tw"><table class="ct pv"><tr><th>${tx("Kota")}</th><th>${tx("Harga jual / unit")}</th><th>${tx("Terjual per hari")}</th><th>${tx("Untung kalau jual di sini")}</th><th>${tx("Harga terendah untuk margin {0}%{1}", [fmt(sl[0].floorMargin || 0), sl[0].floorRelists ? " + " + fmt(sl[0].floorRelists) + tx("× pasang ulang") : ""])}</th></tr>${rows}</table></div><div class="hint" style="margin-top:8px"><b>${tx("Terjual per hari")}</b> ${tx("= jumlah item yang laku per hari (median {0} hari terakhir dari history), bukan jumlah pembeli: Albion hanya mencatat item yang terjual. Harga mengikuti cara jual di pengaturan (instan: order beli tertinggi; sell order: order jual terendah). Untung dihitung seperti rencana: hasil jual bersih di kota itu − station − modal belanja{1}; “—” bila ada harga bahan yang belum lengkap.", [fmt(7), pl.target ? tx(", untuk") + " " + fmt(pl.target) + " item" : ""])}<br><b>${tx("Harga terendah untuk margin")}</b> ${tx("= harga jual per unit paling rendah di kota itu yang masih memberi margin target di pengaturan (untung dibanding modal, setelah pajak, dan setup fee bila sell order; margin 0 = impas). Berhenti menurunkan harga di angka itu; di bawahnya untung Anda kurang dari margin tersebut. Setelah order dipasang, pakai “Batas turun” di kartu Jual hasil.")}</div></section>`;
      }
      function stockHTML(d) {
        const bs = d.stock;
        if (!bs || !bs.length || !d.plan) return "";
        return bs
          .map((b) => {
            const name = nm(d, b.id),
              kind =
                b.label === "raw"
                  ? tx("bahan mentah")
                  : tx("refined tier bawah");
            const known = b.rows.some((c) => c.basisKnown);
            const rows = b.rows
              .map((c) => {
                const price = `${fmt(c.price)}${c.avg ? " (history)" : ""}${c.short > 0 ? `<br><small class="stale">${tx("⚠ order hanya cukup untuk {0} dari {1}", [fmt(b.owned - c.short), fmt(b.owned)])}</small>` : ""}<br><small class="sub">${ago(c.seenAt)}</small>`;
                let vol =
                  '<span class="none">' + tx("belum ada history") + "</span>";
                if (c.hasVolume) {
                  vol = `<b>${fmt(c.perDay)}</b> ${tx("/ hari")}<br><small class="sub">${tx("median {0} hari{1}", [fmt(c.volDays), c.volAgeDays > 3 ? ` · <span class="stale">${tx("data {0} hari lalu", [fmt(c.volAgeDays)])}</span>` : ""])}</small>`;
                  if (c.perDay > 0 && b.owned > c.perDay)
                    vol += `<br><small class="stale">${tx("stok ≈ {0} hari penjualan", [c.sellDays])}</small>`;
                  else if (c.perDay === 0)
                    vol += `<br><small class="stale">${tx("hampir tak ada yang terjual")}</small>`;
                }
                const total = `<b>${fmt(c.total)}</b><br><small class="sub">${tx("{0} / unit bersih", [fmt(c.net)])}</small>`;
                const gain = c.basisKnown
                  ? `<b class="${c.profit >= 0 ? "pos" : "neg"}">${money(c.profit)}</b><br><small class="sub">${tx("{0}% dari modal beli", [spct(c.profitPct)])}</small>`
                  : '<span class="none">—</span>';
                const tags =
                  (c.bestPrice
                    ? ' <span class="badge refine">' +
                      tx("harga tertinggi") +
                      "</span>"
                    : "") +
                  (c.mostSold
                    ? ' <span class="badge raw">' +
                      tx("paling banyak terjual") +
                      "</span>"
                    : "");
                return `<tr><td>${esc(c.city)}${tags}</td><td>${price}</td><td>${vol}</td><td>${total}</td>${known ? `<td>${gain}</td>` : ""}</tr>`;
              })
              .join("");
            return `<section class="card"><h2>${tx("Jual stok {0} ({1}, {2} unit) di kota mana — harga tertinggi dulu", [esc(name), kind, fmt(b.owned)])}</h2><div class="tw"><table class="ct pv"><tr><th>${tx("Kota")}</th><th>${tx("Harga jual / unit")}</th><th>${tx("Terjual per hari")}</th><th>${tx("Hasil jual semua stok")}</th>${known ? "<th>" + tx("Untung vs modal beli") + "</th>" : ""}</tr>${rows}</table></div><div class="hint" style="margin-top:8px"><b>${tx("Terjual per hari")}</b> ${tx("= item yang laku per hari di kota itu (median {0} hari terakhir dari history): makin besar, makin cepat stok Anda laku. Harga mengikuti cara jual di pengaturan (instan: order beli tertinggi; sell order: order jual terendah).", [fmt(7)])} <b>${tx("Hasil jual")}</b> ${tx("sudah dipotong pajak{0} (dan setup fee untuk sell order).{1}", ["", known ? "" : " " + tx("Isi “modal per unit” di form rencana untuk melihat untung dibanding harga beli.")])}</div></section>`;
          })
          .join("");
      }
      function planCopy(d, pl) {
        const part = (it) =>
          !it.id
            ? ""
            : nm(d, it.id) +
              " " +
              (it.remaining > 0
                ? tx("beli") +
                  " " +
                  fmt(it.remaining) +
                  (it.max > 0
                    ? " (≤ " +
                      fmt(it.target > 0 ? it.target : it.max) +
                      (tx(", impas") + " ") +
                      fmt(it.max) +
                      ")"
                    : "")
                : tx("lengkap"));
        const v = {
          go: tx("lanjut"),
          thin: tx("untung tipis"),
          stop: tx("berhenti"),
          none: tx("data belum lengkap"),
        }[pl.verdict];
        return (
          `${tx("Rencana {0}× {1}:", [fmt(pl.target), nm(d, pl.refId)])} ` +
          [part(pl.raw), part(pl.prev)].filter(Boolean).join(" | ") +
          (pl.verdict === "none"
            ? ""
            : ` ${tx("| {0}, selisih {1}", [v, money(pl.profit)])}`) +
          (pl.haul && pl.haul.buyKg > 0
            ? ` ${tx("| angkut {0} kg = {1} trip", [kgf(pl.haul.buyKg), pl.haul.buyTrips])}`
            : "")
        );
      }
      function planDetailHTML(d, after = "") {
        if (d.error)
          return `<section class="card sumcard bad"><h2>${tx("Rencana belum bisa dihitung")}</h2><div class="meta">${esc(PLAN_ERR[d.error] || d.error)}</div></section>`;
        const pl = d.plan;
        lastPlan = pl;
        const T = "T" + pl.tier + (pl.enchant ? "." + pl.enchant : "");
        const stock = pl.stockExit > 0;
        const finish = pl.revenueTotal - pl.feeTotal - pl.buyTotal;
        const titles = {
          none: [tx("Harga belum lengkap untuk menilai rencana"), "warn"],
          go: [
            pl.complete
              ? tx("Bahan sudah lengkap — refine sekarang")
              : tx("Lanjutkan belanja — rencana masih untung"),
            "",
          ],
          thin: [
            pl.complete
              ? tx("Bahan sudah lengkap — refine, untungnya tipis")
              : tx("Masih untung, tapi tipis"),
            "warn",
          ],
          stop: [
            stock
              ? pl.complete
                ? tx(
                    "Bahan lengkap, tapi refine tidak untung — lebih baik jual bahannya",
                  )
                : tx("Berhenti belanja — lebih baik jual stok sekarang")
              : tx("Tidak untung di harga sekarang — jangan mulai belanja"),
            "bad",
          ],
        }[pl.verdict];
        const L = [];
        if (pl.verdict === "none") {
          L.push(
            tx("Cari ini di Market (kota mana saja):") +
              " " +
              pl.missing
                .map((m) => needText(d, m) + " [" + esc(m.id) + "]")
                .join(", "),
          );
        } else {
          const rs = pl.refSell;
          L.push(
            `${tx("Target")} <b>${fmt(pl.target)}× ${esc(nm(d, pl.refId))}</b> ${tx("({0}) · return rate {1}% · station {2} / craft · dijual di", [T, pct1(pl.rrr * 100), fmt(pl.fee)])} <b>${esc(rs.city)}</b> ${tx("{0} → bersih {1} per buah{2}", [fmt(rs.price), fmt(pl.revenue), rs.avg ? ' <span class="sub">' + tx("(perkiraan history)") + "</span>" : ""])}`,
          );
          const cls = pl.profit > 0 ? "pos" : "neg";
          L.push(
            stock
              ? `${tx("Selesaikan: hasil jual bersih {0} − station {1} − belanja sisa {2} =", [fmt(pl.revenueTotal), fmt(pl.feeTotal), fmt(pl.buyTotal)])} <b>${money(finish)}</b> ${tx("· atau jual stok sekarang:")} <b>${fmt(pl.stockExit)}</b> ${tx("→ selisih")} <span class="${cls}">${money(pl.profit)}</span> ${tx("({0}% dari modal {1})", [spct(pl.marginPct), fmt(pl.capital)])}`
              : `${tx("Hasil jual bersih {0} − station {1} − belanja {2} =", [fmt(pl.revenueTotal), fmt(pl.feeTotal), fmt(pl.buyTotal)])} <b class="${cls}">${money(pl.profit)}</b> ${tx("({0}% dari modal)", [spct(pl.marginPct)])}`,
          );
          if (pl.profit > 0)
            L.push(
              `${tx("Ruang gerak harga: hasil refine boleh turun")} <b>${pct1(pl.safetyRef)}%</b> ${tx("sebelum untungnya habis")}` +
                (pl.buyTotal > 0
                  ? `${tx(", dan sisa belanja boleh naik")} <b>${pct1(pl.safetyBuy)}%</b>.`
                  : "."),
            );
          if (pl.basisKnown) {
            const c2 = pl.profitBasis >= 0 ? "pos" : "neg";
            L.push(
              `${tx("Dibanding")} <b>${tx("modal stok Anda")}</b> (${fmt(pl.basisTotal)}): <span class="${c2}">${money(pl.profitBasis)}</span>` +
                (pl.profitBasis < 0 && pl.profit > 0
                  ? " " +
                    tx(
                      "— rugi bila dihitung dari harga beli awal, tetapi modal itu sudah keluar: menyelesaikan rencana tetap memperkecil kerugian dibanding menjual stok sekarang.",
                    )
                  : ""),
            );
          }
          if (!pl.complete && pl.verdict !== "stop")
            L.push(
              '<span class="sub">' +
                tx(
                  "Tidak perlu menunggu target penuh: bahan yang sudah lengkap (mentah + refined tier bawah) bisa langsung di-refine per batch — biaya station dan return rate dihitung per craft, jadi memecah batch tidak menambah biaya.",
                ) +
                "</span>",
            );
          if (pl.raw.exitEst || pl.prev.exitEst)
            L.push(
              '<span class="stale">' +
                tx(
                  "Harga jual stok belum tertangkap; stok dinilai dengan harga beli ulang (perkiraan). Cari item itu di Market untuk angka yang pasti.",
                ) +
                "</span>",
            );
          if (pl.estimated)
            L.push(
              '<span class="sub">' +
                tx(
                  "≈ sebagian harga berasal dari history (perkiraan konservatif).",
                ) +
                "</span>",
            );
        }
        let out = `<section class="card sumcard ${titles[1]}"><h2>${titles[0]}</h2><div class="meta">${L.join("<br>")}</div>
    <button class="copy" data-text="${esc(planCopy(d, pl))}">${tx("Salin ringkasan")}</button></section>`;

        const lists = [
          [pl.raw, tx("mentah")],
          [pl.prev, tx("refined tier bawah")],
        ]
          .filter((x) => x[0].id && x[0].remaining > 0 && x[0].buyList.length)
          .map(
            (x) =>
              '<div class="meta">' +
              buyListLine(
                "<b>" + esc(nm(d, x[0].id)) + "</b>",
                x[0].buyList,
                x[0].noData,
              ) +
              "</div>",
          )
          .join("");
        out += `<section class="card"><h2>${tx("Daftar belanja · {0}× {1}", [fmt(pl.target), esc(nm(d, pl.refId))])}</h2>
    <div class="tw"><table class="ct pl"><tr><th>${tx("Bahan")}</th><th>${tx("Butuh (bersih)")}</th><th>${tx("Stok dipakai")}</th><th>${tx("Sisa beli")}</th><th>${tx("Harga termurah sekarang")}</th><th>${tx("Batas beli")}</th><th>${tx("Biaya sisa")}</th><th>${tx("Status")}</th></tr>
    ${planRow(d, pl, pl.raw, tx("mentah"))}${planRow(d, pl, pl.prev, tx("refined tier bawah"))}</table></div>
    <div data-slot="mv-stock"></div><div class="meta" style="margin-top:8px">${tx("Butuh (bersih) = resep × (1 − return rate), karena sebagian bahan kembali setelah craft. “Sekali craft” = jumlah yang harus ada di tangan bila seluruh target di-craft sekaligus.")} <b>${tx("Batas beli")}</b>${tx(": ≤ harga itu masih untung ≥ {0}% dari modal, “impas” = di atas itu rencana mulai rugi dibanding menjual stok.", [pct1(pl.targetMargin)])}</div>${lists}</section>`;
        out += after + `<section class="card"><h2>Mount &amp; kapasitas angkut</h2><div data-slot="mv-haul"></div></section>` + haulHTML(d, pl);
        out += driftHTML(d, pl);
        return out;
      }

