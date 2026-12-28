      /* ---------- status & banners ---------- */
      function renderStatus(s) {
        const age = s.lastPacket ? s.now - s.lastPacket : null;
        const live = s.listening && age !== null && age < 30;
        $("#status").innerHTML =
          `<span class="dot ${live ? "on" : s.listening ? "" : "off"}"></span>` +
          (live
            ? tx("Menangkap")
            : s.listening
              ? tx("Menunggu game")
              : tx("Tidak menangkap")) +
          (s.serverName ? ` · ${esc(s.serverName)}` : "") +
          (s.locationName ? ` · ${esc(s.locationName)}` : "") +
          ` ${tx("· paket {0} · tersimpan: {1} order · {2} titik history", [s.lastPacket ? ago(s.lastPacket) : "—", fmt(s.database.orders), fmt(s.database.history || 0)])}`;
        const b = [];
        if (s.error)
          b.push(
            `<div class="banner err">${tx("Penangkap paket gagal: {0}", [esc(s.error)])}<br>${tx("Pastikan")} <b>${tx("Npcap")}</b> ${tx("terpasang (mode WinPcap API-compatible), lalu jalankan ulang program.")}</div>`,
          );
        else if (!s.listening)
          b.push(
            `<div class="banner">${tx("Belum ada adapter jaringan yang terbuka. Pastikan Npcap terpasang dan jaringan aktif.")}</div>`,
          );
        else if (!live)
          b.push(
            `<div class="banner">${tx("Menunggu paket dari game… pastikan Albion Online berjalan.")}</div>`,
          );
        if (!s.namesLoaded)
          b.push(
            `<div class="banner">${tx("Opsional: taruh")} <code>${tx("items.txt")}</code> ${tx("di")} <code>${esc(s.dataDir)}</code> ${tx("agar nama item tampil dan bisa dicari dengan nama (dibaca otomatis). Daftar order tetap berjalan tanpa file ini, tetapi harga dari history butuh file ini (history memakai nomor item).")}</div>`,
          );
        $("#banners").innerHTML = b.join("");
      }

      /* ---------- kota ---------- */
      async function loadCities() {
        const list = await api("/api/cities");
        const key = JSON.stringify(list.map((c) => [c.id, c.items]));
        if (key === cityKey) return;
        cityKey = key;
        const sel = $("#city");
        sel.innerHTML =
          '<option value="">' +
          tx("Semua kota") +
          "</option>" +
          list
            .map(
              (c) =>
                `<option value="${esc(c.id)}">${esc(c.name)}${c.items ? " (" + c.items + ")" : ""}</option>`,
            )
            .join("");
        if (city && !list.some((c) => c.id === city)) {
          city = "";
          store.set("city", "");
        }
        sel.value = city;
      }
      const cityQS = () => (city ? "&city=" + encodeURIComponent(city) : "");

      /* ---------- main loop ---------- */
      async function load() {
        if (isCraft()) return view === "plan" ? craftLoad() : craftAll();
        if (view === "chk")
          return chkHTML(await api("/api/checklist" + chkQS()));
        if (view === "trip") return tripHTML(await api("/api/trip" + tripQS()));
        if (view === "stab")
          return stabHTML(await api("/api/stability" + stabQS()));
        if (view === "plan") {
          const asked = planQS();
          let d = await api("/api/plan" + asked);
          const fit = d.plan?.haul;
          if (planSet.autoFit === "1" && asked === planQS() && fit && !fit.maxCapped && fit.suggest > 0 && fit.suggest !== d.plan.target) {
            planSet.target = String(fit.suggest);
            $("#p-target").value = planSet.target;
            savePlans();
            d = await api("/api/plan" + planQS());
          }
          if (planSet.oxOn === "1")
            d.ox = await api("/api/mount" + mountQSFor(planSet));
          ovCache[planSet.id] = { at: Date.now(), d };
          await refreshOverview();
          const direct = (async () => {
          try {
            const pl = d.plan;
            const x = await api("/api/direct?id=" + encodeURIComponent(pl.refId) + "&qty=" + pl.target + "&src=" + planSet.src + (crOpts().safe ? "&safe=1" : ""));
            return directHTML(d, pl, x.buy);
          } catch (e) {} // tanpa kartu ini bila harga gagal dimuat
          return "";
          })();
          const orders = (async () => {
          try {
            const pl = d.plan;
            const rows = await Promise.all([pl.raw, pl.prev].filter((it) => it.id && (it.remaining > 0 || boLoad()[planSet.id + "|" + it.id]?.orders?.length)).map(async (it) => ({
              it,
              top: (await api("/api/direct?id=" + encodeURIComponent(it.id) + "&src=orders" + (crOpts().safe ? "&safe=1" : ""))).top,
            })));
            return orderHTML(d, pl, rows);
          } catch (e) {} // tanpa kartu ini bila harga gagal dimuat
          return "";
          })();
          const selling = (async () => {
          try {
            const pl = d.plan;
            return sellHTML(d, pl, await api("/api/direct?id=" + encodeURIComponent(pl.refId) + "&src=orders" + (crOpts().safe ? "&safe=1" : "")));
          } catch (e) {} // tanpa kartu ini bila harga gagal dimuat
          return "";
          })();
          const [directCard, orderCard, sellCard] = await Promise.all([direct, orders, selling]);
          const p0 = d.plan;
          const got = p0?.bought ? `<section class="card"><div class="meta">Sudah beli jadi <b>${fmt(p0.bought)}</b> dari target ${fmt(p0.target)}, modal ${fmt(p0.boughtTotal)} (sudah dikurangkan dari untung). Sisa di-refine: <b>${fmt(p0.target - p0.bought)}</b>.</div></section>` : "";
          return plansHTML() + shortBanner(d) + got + planDetailHTML(d, orderCard) + directCard + salesHTML(d) + sellCard + stockHTML(d) + `<section class="card"><h2>Ox setelah pengantaran</h2><div data-slot="mv-ox"></div></section>` + (d.ox ? mountHTML(d.ox) : "");
        }
        if (view === "calc") {
          const d = await api("/api/calc" + calcQS());
          try {
            d.stab = await api("/api/stability" + calcStabQS());
          } catch (e) {} // tanpa lencana bila stabilitas gagal dimuat
          return calcHTML(d);
        }
        if (pinned)
          return ordersHTML([
            await api(
              "/api/orders/item?n=" +
                nShow +
                "&id=" +
                encodeURIComponent(pinned.id) +
                cityQS(),
            ),
          ]);
        return ordersHTML(
          await api("/api/orders/recent?limit=6&n=" + nShow + cityQS()),
        );
      }
      let tickN = 0;
      async function tick() {
        if (busy || document.hidden) return;
        busy = true;
        try {
          renderStatus(await api("/api/status"));
          if (view === "orders" && tickN++ % 5 === 0) await loadCities();
          if (view === "plan" && !dirty && lastHTML !== "") {
            const typing = document.activeElement?.matches("#view input:not([type=checkbox]), #view select");
            if (typing || Date.now() - planAt < 6000) return;
          }
          dirty = false;
          planAt = Date.now();
          const html = await load();
          // redraw around a focused field, unless something is being typed in it
          const f = document.activeElement?.matches("#view input[data-own], #view [data-bo], #view [data-so]") ? document.activeElement : null;
          const a = document.activeElement;
          const inField = a?.matches("#view input:not([type=checkbox]), #view select");
          // periodic refresh never redraws under the cursor; only an edit (lastHTML = "") does
          if (html !== lastHTML && !(inField && lastHTML !== "") && !(f && (f.tagName === "SELECT" || f.value !== f.defaultValue))) {
            const inMv = a?.closest(".mv"), y = scrollY;
            // a half-typed lot or an open list: redraw later
            if (inMv && (a.tagName === "SELECT" || (a.classList.contains("lot-in") && a.value))) return;
            parkInputs();
            $("#view").innerHTML = html;
            placeInputs();
            lastHTML = html;
            const next = inMv ? a : f && $("#view " + Object.entries(f.dataset).map(([k, v]) => `[data-${k}="${v}"]`).join(""));
            if (next) {
              next.focus({ preventScroll: true });
              if (next.tagName === "INPUT") {
                const v = next.value; // writing the value again puts the cursor at the end
                next.value = "";
                next.value = v;
              }
              scrollTo(scrollX, y);
            }
          }
        } catch (e) {
          $("#status").innerHTML =
            '<span class="dot off"></span>' +
            tx("Tidak bisa menghubungi program (") +
            esc(e.message) +
            ")";
        } finally {
          busy = false;
        }
      }
      /* Plan inputs live inside their cards; #planbar holds them while there is no card. */
      const MOVED = ["mv-stock", "mv-haul", "mv-ox"].map((id) => {
        const el = document.getElementById(id), home = document.createComment(id);
        el.before(home);
        return { el, home };
      });
      function parkInputs() {
        for (const m of MOVED) if (m.home.nextSibling !== m.el) m.home.after(m.el);
      }
      function placeInputs() {
        for (const m of MOVED) document.querySelector(`#view [data-slot="${m.el.id}"]`)?.append(m.el);
      }
