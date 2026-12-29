      /* ---------- Daftar order ---------- */
      function sideHTML(label, cls, sd) {
        if (!sd || !sd.count)
          return `<div class="side ${cls}"><h4>${label}</h4><div class="none">${tx("belum ada data")}</div></div>`;
        const rows = sd.top
          .map(
            (e) =>
              `<tr><td>${fmt(e.price)}</td><td>×${fmt(e.amount)}</td></tr>`,
          )
          .join("");
        return `<div class="side ${cls}"><h4>${label}</h4>
    <div class="range">${fmt(sd.min)} – ${fmt(sd.max)}</div>
    <div class="meta">${tx("median {0} · {1} order", [fmt(sd.median), sd.count])}</div>
    <table>${rows}</table></div>`;
      }
      function copyText(it, g) {
        const part = (sd, l) =>
          sd && sd.count
            ? `${l} ${fmt(sd.min)}–${fmt(sd.max)} (median ${fmt(sd.median)})`
            : `${l} -`;
        return `${it.name || it.id} @ ${g.place} ${g.qualityName}: ${part(g.sell, tx("jual"))} | ${part(g.buy, tx("beli"))}`;
      }
      function ordersHTML(list) {
        if (!list.length)
          return city
            ? `<div class="empty">${tx("Belum ada order untuk")} <b>${esc(city)}</b>${tx(". Di game, buka Market {0} lalu cari item.", [esc(city)])}</div>`
            : '<div class="empty">' +
                tx("Belum ada order. Di game, buka") +
                " <b>Market</b> " +
                tx("lalu cari item — daftar order muncul di sini otomatis.") +
                "</div>";
        return list
          .map((it) => {
            if (!it.groups.length)
              return `<section class="card">${title(it)}<div class="empty">${tx("Belum ada order item ini{0}.", [city ? " di " + esc(city) : ""])}</div></section>`;
            return `<section class="card">${title(it)}${it.groups
              .map(
                (g) => `<div class="grp">
      <div class="gh">${esc(g.place)} · ${esc(g.qualityName)} <span>${esc(g.serverName)} · ${ago(g.seenAt)}</span></div>
      <div class="cols">${sideHTML(tx("Dijual (order jual)"), "sell", g.sell)}${sideHTML(tx("Dicari (order beli)"), "buy", g.buy)}</div>
      <button class="copy" data-text="${esc(copyText(it, g))}">${tx("Salin ringkasan")}</button>
    </div>`,
              )
              .join("")}</section>`;
          })
          .join("");
      }

