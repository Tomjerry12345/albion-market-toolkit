      function stabHTML(d) {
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
        if (!d.historyPoints)
          return (
            '<section class="card sumcard warn"><h2>' +
            tx("Belum ada history harga") +
            '</h2><div class="meta">' +
            tx(
              "Di game, buka Market lalu klik item (bahan mentah, refined, refined tier bawah) →",
            ) +
            " <b>" +
            tx("grafik harga") +
            "</b>" +
            tx(
              ", dengan rentang waktu terpanjang. Ulangi di beberapa kota. Setiap grafik yang dibuka tersimpan di sini.",
            ) +
            "</div></section>"
          );
        let out = "";
        const b = d.best;
        if (b) {
          const f = d.families.find((x) => x.id === d.bestFamily);
          out += `<section class="card sumcard"><h2>${tx("Paling stabil: {0} (T{1}{2})", [esc(nm(d, b.refId)), b.tier, b.enchant ? "." + b.enchant : ""])}</h2><div class="meta">
      ${tx("Margin median")} <b class="pos">${spct(b.median)}%</b>${tx(", untung di")} <b>${pct1(b.profPct)}%</b> ${tx("hari, 1 dari 5 hari terlemah masih {0}%. {1} {2}", [spct(b.weak), b.nextN > 0 ? `${tx("Dari hari yang untung,")} <b>${pct1(b.nextPct)}%</b> ${tx("masih untung keesokan harinya.")}` : "", d.hold >= 1 && b.holdN > 0 ? `${tx("Beli dicicil {0} hari lalu jual: untung di", [d.hold])} <b>${pct1(b.holdPct)}%</b> ${tx("percobaan.")}` : ""])}
      <br><span class="sub">${tx("Rute: beli {0}{1}, jual {2}. {3}", [esc(b.rawCity), b.prevCity ? " + " + esc(b.prevCity) : "", esc(b.sellCity), f ? esc(f.name) : ""])}</span></div></section>`;
        } else {
          out +=
            '<section class="card sumcard warn"><h2>' +
            tx("Belum ada tier yang stabil") +
            '</h2><div class="meta">' +
            tx("Tier disebut") +
            " <b>stabil</b> " +
            tx(
              "bila ≥ 90% harinya untung dan hari-hari terlemahnya masih mencapai target margin. Lengkapi history, atau longgarkan target margin di pengaturan.",
            ) +
            "</div></section>";
        }
        const hold =
          d.hold >= 1
            ? `<b>${tx("Setelah {0} hari", [d.hold])}</b> ${tx("= bahan dibeli merata selama {0} hari, hasil dijual sehari setelahnya, diuji di setiap awal hari yang ada datanya.", [d.hold])} `
            : "";
        out += `<div class="hint" style="margin-top:10px">${tx("Margin = (hasil jual bersih − biaya bahan − station) / biaya, per hari, dari harga")} <b>${tx("transaksi")}</b> ${tx("history (bukan order) dan kota yang tetap selama periode.")} <b>${tx("Hari lemah")}</b> ${tx("= 1 dari 5 hari margin-nya di bawah angka ini.")} <b>${tx("Bertahan besok")}</b> ${tx("= dari hari yang untung, berapa % hari berikutnya masih untung. {0}⚠ pada hari terakhir = margin jauh di atas biasanya, jangan terkecoh. Hari terakhir bisa belum penuh.", [hold])}</div>`;
        for (const f of d.families) {
          out += `<section class="card"><h2>${esc(f.name)}</h2>`;
          if (f.note) {
            out += `<div class="meta">${esc(f.note)}</div></section>`;
            continue;
          }
          out += `<div class="tw"><table class="ct st"><tr><th>${tx("Tier")}</th><th>${tx("Margin median")}</th><th>${tx("Hari untung")}</th><th>${tx("Hari lemah")}</th><th>${tx("Bertahan besok")}</th><th>${tx("Setelah {0} hari", [d.hold])}</th><th>${tx("Hari terakhir")}</th><th>${tx("Terjual / hari")}</th><th>${tx("Grafik")}</th><th>${tx("Penilaian")}</th></tr>${f.rows.map((r) => stabRow(d, r)).join("")}</table></div></section>`;
        }
        return out;
      }

