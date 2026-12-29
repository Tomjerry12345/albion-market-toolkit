      /* ---------- Mount: jual atau Travel Planner ---------- */
      function mountQSFor(p) {
        const c = calcSet,
          e = (v) => encodeURIComponent(v === "" || v == null ? 0 : v);
        return (
          "?tier=" +
          p.oxTier +
          "&at=" +
          encodeURIComponent(p.oxAt) +
          "&next=" +
          encodeURIComponent(p.oxNext) +
          "&oxqty=" +
          e(p.oxQty || 1) +
          "&oxKg=" +
          e(p.oxKg) +
          "&dist=" +
          p.oxDist +
          "&tp=" +
          e(p.oxTp) +
          "&mult=" +
          e(p.oxMult || 1) +
          "&factor=" +
          e(p.oxFactor || 1) +
          "&rideMin=" +
          e(p.oxRide) +
          "&silverMin=" +
          e(p.oxSilver) +
          "&premium=" +
          (c.premium ? 1 : 0) +
          "&avoid=" +
          (c.avoid ? 1 : 0) +
          "&instant=" +
          (c.sell === "instant" ? 1 : 0) +
          "&src=" +
          p.src
        );
      }
      function mQuote(q) {
        if (!q) return "—";
        return `${fmt(q.price)}${q.avg ? " (history)" : ""} · ${esc(q.city)} · ${ago(q.seenAt)}`;
      }
      function mountHTML(d) {
        if (d.error)
          return `<section class="card sumcard warn"><h2>${tx("Pengaturan belum lengkap")}</h2><div class="meta">${esc(d.error)}</div></section>`;
        const m = d.mount,
          name = nm(d, m.itemId),
          at = esc(m.at),
          next = esc(m.next),
          ms = m.missing || [],
          needTxt = (x) =>
            x === "request" ? tx("order beli") : tx("order jual");
        const missTxt = [];
        let mi = 0;
        if (m.at !== m.next && !m.sell && ms[mi])
          missTxt.push(
            `${tx("{0} {1} di {2}", [needTxt(ms[mi++].need), esc(name), at])}`,
          );
        if (m.at !== m.next && !m.rebuy && ms[mi])
          missTxt.push(
            `${tx("{0} {1} di {2}", [needTxt(ms[mi++].need), esc(name), next])}`,
          );
        const titles = {
          sell: `${tx("Jual {0} di {1}, beli lagi di {2}", [esc(name), at, next])}`,
          planner: `${tx("Bawa {0} dengan Travel Planner ke {1}", [esc(name), next])}`,
          ride: `${tx("Naik {0} ke {1}", [esc(name), next])}`,
          keep: `${tx("Simpan {0}: sudah di {1}", [esc(name), next])}`,
        };
        let out = "";
        if (m.choice) {
          out += `<section class="card sumcard${m.complete ? "" : " warn"}"><h2>${m.complete ? titles[m.choice] : tx("Opsi jual belum bisa dibandingkan")}</h2><div class="meta">`;
          if (m.saving > 0)
            out += `${tx("Lebih murah")} <b class="pos">${fmt(m.saving)}</b> ${tx("silver dibanding pilihan termurah berikutnya.")}`;
          if (!m.complete)
            out += ` <span class="stale">${tx("⚠ Belum bisa dibandingkan penuh{0}.", [missTxt.length ? " " + tx("— butuh:") + " " + missTxt.join(", ") : ""])}</span>`;
          out += `</div></section>`;
        } else {
          out += `<section class="card sumcard warn"><h2>${tx("Belum ada pilihan yang bisa dihitung")}</h2><div class="meta">${tx("{0} Travel Planner tidak melayani Caerleon.", [missTxt.length ? tx("Butuh:") + " " + missTxt.join(", ") + "." : ""])}</div></section>`;
        }
        const best = (k) =>
          m.choice === k && m.complete
            ? ' <span class="badge refine">' + tx("Termurah") + "</span>"
            : "";
        let rows = "";
        if (m.at !== m.next) {
          rows += m.sellOk
            ? `<tr><td>${tx("Jual di {0}, beli di {1}{2}", [at, next, best("sell")])}</td><td>${tx("Jual: {0}", [mQuote(m.sell)])}<br>${tx("Bersih setelah pajak:")} <b>${fmt(m.sellNetTotal)}</b><br>${tx("Beli ulang: {0} →", [mQuote(m.rebuy)])} <b>${fmt(m.rebuyTotal)}</b></td><td><b>${fmt(m.sellCost)}</b></td></tr>`
            : `<tr><td>${tx("Jual di {0}, beli di {1}", [at, next])}</td><td class="none">${tx("Belum lengkap{0}.", [missTxt.length ? " " + tx("— butuh") + " " + missTxt.join(", ") : ""])}<br>${m.sell ? tx("Jual:") + " " + mQuote(m.sell) : ""}${m.rebuy ? tx("Beli ulang:") + " " + mQuote(m.rebuy) : ""}</td><td>—</td></tr>`;
          rows += m.plannerOk
            ? `<tr><td>${tx("Travel Planner{0}", [best("planner")])}</td><td>${m.plannerEstimated ? tx("Perkiraan rumus (jarak") + " " + m.distance + tx("); cek harga asli di game dan isi kolom “Biaya Planner dari game”.") : tx("Angka dari game.")}</td><td><b>${fmt(m.plannerCost)}</b></td></tr>`
            : `<tr><td>${tx("Travel Planner")}</td><td class="none">${tx("Tidak tersedia: Planner tidak melayani Caerleon.")}</td><td>—</td></tr>`;
          if (m.rideOn)
            rows += `<tr><td>${tx("Naik ox sendiri{0}", [best("ride")])}</td><td>${tx("Waktu yang Anda isi dikali nilai waktu. Risiko di jalan tidak ikut dihitung.")}</td><td><b>${fmt(m.rideCost)}</b></td></tr>`;
          out += `<section class="card"><h2>${tx("Biaya punya {0} ox di {1}", [fmt(m.qty), next])}</h2><div class="tw"><table class="ct pv"><tr><th>${tx("Pilihan")}</th><th>${tx("Rincian")}</th><th>${tx("Biaya (silver)")}</th></tr>${rows}</table></div></section>`;
        }
        if (m.plannerOk && m.sell && m.rebuy) {
          out += `<section class="card sumcard"><h2>${tx("Batas impas jual vs Planner (per ox)")}</h2><div class="meta">`;
          out += m.sellAlwaysWins
            ? `${tx("Harga beli ulang di {0} (", [next])}<b>${fmt(m.rebuy.price)}</b>${tx(") sudah di bawah biaya Planner per ox, jadi menjual tidak mungkin kalah dari Planner.")}`
            : `${tx("Menjual mengalahkan Planner bila harga jual ox di {0}", [at])} <b>≥ ${fmt(m.sellMinPrice)}</b> ${tx("(sekarang {0}), atau bila beli ulang di {1}", [fmt(m.sell.price), next])} <b>≤ ${fmt(m.rebuyMaxPrice)}</b> ${tx("(sekarang {0}).", [fmt(m.rebuy.price)])}`;
          out += `</div></section>`;
        }
        if (
          m.rebuyBest &&
          m.rebuy &&
          m.rebuyBest.city !== m.next &&
          m.rebuyBest.price < m.rebuy.price
        )
          out += `<div class="hint">${tx("Ox lebih murah di {0}: {1} (di {2}: {3}). Bila rute berikutnya bisa mulai dari sana, hitung ulang dengan kota itu.", [esc(m.rebuyBest.city), fmt(m.rebuyBest.price), next, fmt(m.rebuy.price)])}</div>`;
        for (const n of m.notes || [])
          out += `<div class="hint">${esc(n)}</div>`;
        return out;
      }

