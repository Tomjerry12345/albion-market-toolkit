      /* ---------- cek history: kapan grafik harga terakhir dibuka per item & kota ---------- */
      function chkQS() {
        return (
          "?ench=" +
          encodeURIComponent(chkSet.ench) +
          (chkSet.fam ? "&fam=" + encodeURIComponent(chkSet.fam) : "")
        );
      }
      function ckState(it, c, stale) {
        if (!it.known) return { st: "na", ts: 0 };
        const ts = (it.checked || {})[c] || 0;
        if (!ts) return { st: "never", ts: 0 };
        return { st: Date.now() / 1000 - ts > stale ? "stale" : "fresh", ts };
      }
      function ckCell(it, c, stale, withName) {
        const k = ckState(it, c, stale);
        const nameLine = withName
          ? `<small>${esc(it.name || it.id)}</small>`
          : "";
        if (k.st === "na") return '<td class="ck ck-na">—</td>';
        if (k.st === "never")
          return `<td class="ck ck-never"><b>${tx("Belum dicek")}</b>${nameLine}</td>`;
        return `<td class="ck ck-${k.st}">${k.st === "fresh" ? "✓" : tx("⚠ basi ·")} ${ago(k.ts)}${nameLine}</td>`;
      }
      const ckTier = (it, d) => "T" + it.tier + (d.ench ? "." + d.ench : "");
      function ckCount(d, c, stale) {
        const n = { never: 0, stale: 0, fresh: 0, todo: [] };
        for (const f of d.families)
          for (const it of f.items) {
            const k = ckState(it, c, stale);
            if (k.st === "na") continue;
            n[k.st]++;
            if (k.st !== "fresh") n.todo.push({ it, st: k.st, ts: k.ts });
          }
        n.todo.sort((a, b) =>
          a.st === b.st ? a.ts - b.ts : a.st === "never" ? -1 : 1,
        );
        return n;
      }
      function chkHTML(d) {
        if (!d.namesLoaded)
          return (
            '<section class="card sumcard warn"><h2>' +
            tx("Daftar nama item belum dimuat") +
            '</h2><div class="meta">' +
            tx("History disimpan dengan nomor item, jadi program butuh") +
            " <b>items.txt</b>" +
            tx(". Jalankan") +
            " <b>get-items.cmd</b> " +
            tx("lalu mulai ulang program.") +
            "</div></section>"
          );
        const hours =
            parseFloat(chkSet.hours) > 0 ? parseFloat(chkSet.hours) : 3,
          stale = hours * 3600;
        let cities,
          note = "";
        if (chkSet.city === "auto") {
          if (d.currentCity) cities = [d.currentCity];
          else {
            cities = d.cities;
            note = tx(
              "Game belum menunjukkan Anda berada di sebuah kota, jadi semua kota ditampilkan.",
            );
          }
        } else if (d.cities.includes(chkSet.city)) cities = [chkSet.city];
        else cities = d.cities;
        const single = cities.length === 1,
          only = !!chkSet.only;
        let out = "";
        if (note)
          out += `<section class="card"><div class="meta">${esc(note)}</div></section>`;

        if (single) {
          const c = cities[0],
            n = ckCount(d, c, stale),
            pin = chkSet.city === "auto" ? "📍 " : "";
          out += `<section class="card sumcard${n.todo.length ? " warn" : ""}"><h2>${pin}${esc(c)}: ${n.todo.length ? n.todo.length + (" " + tx("item perlu dicek history-nya")) : tx("semua item sudah dicek ✓")}</h2>
      <div class="meta">${tx("{0} belum pernah dicek · {1} dicek lebih dari {2} jam lalu · {3} masih baru (dalam {4} jam)", [fmt(n.never), fmt(n.stale), hours, fmt(n.fresh), hours])}</div>`;
          if (n.todo.length)
            out +=
              '<div class="ckchips">' +
              n.todo
                .map(
                  (t) =>
                    `<span class="ckchip ${t.st}">${esc(ckTier(t.it, d))} ${esc(t.it.name || t.it.id)}${t.st === "stale" ? " · " + ago(t.ts) : ""}</span>`,
                )
                .join("") +
              "</div>";
          out += "</section>";
        } else {
          out +=
            `<section class="card"><h2>${tx("Ringkasan per kota")}</h2><div class="tw"><table class="ct ck"><tr><th>${tx("Kota")}</th><th>${tx("Belum dicek")}</th><th>${tx("Basi (&gt; {0} j)", [hours])}</th><th>${tx("Baru")}</th></tr>` +
            cities
              .map((c) => {
                const n = ckCount(d, c, stale);
                return `<tr><td>${c === d.currentCity ? "📍 " : ""}${esc(c)}</td><td class="ck ${n.never ? "ck-never" : ""}">${fmt(n.never)}</td><td class="ck ${n.stale ? "ck-stale" : ""}">${fmt(n.stale)}</td><td class="ck ck-fresh">${fmt(n.fresh)}</td></tr>`;
              })
              .join("") +
            "</table></div></section>";
        }

        let shown = 0;
        for (const f of d.families) {
          if (f.note) {
            out += `<section class="card"><h2>${esc(f.name)}</h2><div class="meta">${esc(f.note)}</div></section>`;
            shown++;
            continue;
          }
          let rows = "";
          if (single && !d.craft) {
            const c = cities[0],
              tiers = {};
            for (const it of f.items)
              (tiers[it.tier] = tiers[it.tier] || {})[it.kind] = it;
            for (const t of Object.keys(tiers).sort((a, b) => a - b)) {
              const r = tiers[t];
              if (
                only &&
                ["raw", "refined"].every(
                  (k) =>
                    !r[k] ||
                    ["fresh", "na"].includes(ckState(r[k], c, stale).st),
                )
              )
                continue;
              rows += `<tr><td><b>${esc(ckTier(r.raw || r.refined, d))}</b></td>${r.raw ? ckCell(r.raw, c, stale, true) : "<td></td>"}${r.refined ? ckCell(r.refined, c, stale, true) : "<td></td>"}</tr>`;
            }
            if (rows)
              out += `<section class="card"><h2>${esc(f.name)}</h2><div class="tw"><table class="ct ck"><tr><th>${tx("Tier")}</th><th>${tx("Bahan mentah")}</th><th>${tx("Refined")}</th></tr>${rows}</table></div></section>`;
          } else {
            for (const it of f.items) {
              if (
                only &&
                cities.every((c) =>
                  ["fresh", "na"].includes(ckState(it, c, stale).st),
                )
              )
                continue;
              rows += `<tr><td><b>${esc(ckTier(it, d))}</b> ${esc(it.name || it.id)}</td>${cities.map((c) => ckCell(it, c, stale, false)).join("")}</tr>`;
            }
            if (rows)
              out += `<section class="card"><h2>${esc(f.name)}</h2><div class="tw"><table class="ct ck"><tr><th>${tx("Item")}</th>${cities.map((c) => `<th class="${c === d.currentCity ? "cur" : ""}">${c === d.currentCity ? "📍 " : ""}${esc(c)}</th>`).join("")}</tr>${rows}</table></div></section>`;
          }
          if (rows) shown++;
        }
        if (only && !shown)
          out += `<section class="card sumcard"><h2>${tx("Semua item sudah dicek ✓")}</h2><div class="meta">${tx("Tidak ada item yang belum dicek atau lebih lama dari {0} jam{1}.", [hours, single ? " di " + esc(cities[0]) : ""])}</div></section>`;
        return out;
      }

