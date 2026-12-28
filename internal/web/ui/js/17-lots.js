      /* ---------- Modal rata-rata dari beberapa pembelian: "harga = jumlah" ---------- */
      const LOT_KEYS = {
        raw: ["rawLots", "rawCost", "rawOwned"],
        prev: ["prevLots", "prevCost", "prevOwned"],
      };
      const lotNote = { raw: "", prev: "" };
      function parseLots(text) {
        const lots = [],
          bad = [];
        for (const part of String(text).split(/[\n;,]+/)) {
          const t = part.trim();
          if (!t) continue;
          const m = t.match(/^([\d.]+)\s*(?:=|x|\*|:|\s)\s*([\d.]+)$/i);
          const pr = m ? parseFloat(m[1]) : NaN,
            q = m ? parseFloat(m[2]) : NaN;
          if (m && pr >= 0 && q > 0) lots.push([pr, q]);
          else bad.push(t);
        }
        return { lots, bad };
      }
      function lotAvg(lots) {
        let q = 0,
          v = 0;
        for (const [pr, n] of lots) {
          q += n;
          v += pr * n;
        }
        return { qty: q, avg: q > 0 ? v / q : 0 };
      }
      function lotsOf(kind) {
        const [lk, ck, ok] = LOT_KEYS[kind];
        if (!Array.isArray(planSet[lk])) {
          // migrasi dari angka rata-rata lama
          const c = parseFloat(planSet[ck]),
            o = parseFloat(planSet[ok]);
          planSet[lk] = c > 0 ? [[c, o > 0 ? o : 1]] : [];
        }
        return planSet[lk];
      }
      function renderLots(kind) {
        const [lk, ck] = LOT_KEYS[kind],
          lots = lotsOf(kind),
          a = lotAvg(lots);
        const avg = a.qty > 0 ? Math.round(a.avg * 100) / 100 : "";
        $("#p-" + ck).value = avg;
        planSet[ck] = String(avg);
        const f2 = (n) =>
          new Intl.NumberFormat(LOC, { maximumFractionDigits: 2 }).format(n);
        $("#lotout-" + kind).innerHTML =
          lots
            .map(
              (l, i) =>
                `<span class="lot">${f2(l[0])} = ${fmt(l[1])}<button data-lot="${kind}" data-del="${i}" title="${tx("Hapus")}">×</button></span>`,
            )
            .join("") +
          (lots.length
            ? `<span class="lotsum">${tx("Total")} <b>${fmt(a.qty)}</b> ${tx("unit · rata-rata")} <b>${f2(a.avg)}</b>` +
              ` <button class="lotact" data-lot="${kind}" data-clear="1">${tx("hapus semua")}</button></span>`
            : "");
      }
      function moveStock(kind, n) {
        const k = LOT_KEYS[kind][2];
        planSet[k] = String(Math.max(0, (+planSet[k] || 0) + n));
        $("#p-" + k).value = planSet[k];
      }
      function changeLots(kind) {
        store.set("plan", JSON.stringify(planSet));
        renderLots(kind);
        onPlanInput();
      }
      function addLots(inp) {
        const kind = inp.dataset.kind,
          r = parseLots(inp.value);
        if (!r.lots.length && !r.bad.length) return;
        inp.classList.toggle("bad", r.bad.length > 0);
        if (r.bad.length) {
          inp.title =
            tx("Tidak terbaca:") +
            " " +
            r.bad.join(", ") +
            (" " + tx("— tulis harga = jumlah"));
          if (!r.lots.length) return;
        }
        lotsOf(kind).push(...r.lots);
        moveStock(kind, lotAvg(r.lots).qty);
        inp.value = r.bad.join(", ");
        inp.classList.toggle("bad", r.bad.length > 0);
        changeLots(kind);
      }
      document.querySelectorAll(".lot-in").forEach((inp) => {
        inp.addEventListener("keydown", (e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            addLots(inp);
          }
        });
        inp.addEventListener("blur", () => addLots(inp));
      });
      for (const kind of ["raw", "prev"])
        $("#lotout-" + kind).addEventListener("click", (e) => {
          const b = e.target.closest("button[data-lot]");
          if (!b) return;
          const kind = b.dataset.lot,
            lots = lotsOf(kind);
          let gone = [];
          if (b.dataset.del != null) gone = lots.splice(+b.dataset.del, 1);
          else if (b.dataset.clear) gone = lots.splice(0);
          moveStock(kind, -lotAvg(gone).qty);
          changeLots(kind);
        });
      function syncPlanUI() {
        fillOxCities();
        for (const k of PLAN_KEYS) $("#p-" + k).value = planSet[k];
        $("#p-autoFit").checked = planSet.autoFit === "1";
        $("#p-oxLoad").value = planSet.mountTier
          ? oxLoadOf(planSet.mountTier) || ""
          : "";
        applyMountCalc();
        renderLots("raw");
        renderLots("prev");
        togglePlanFields();
      }
