      function syncCalcUI() {
        $("#c-gather").value = calcSet.gather;
        $("#c-qty").value = calcSet.qty;
        $("#c-ench").value = calcSet.ench;
        $("#c-fam").value = calcSet.fam;
        $("#c-rate").value = calcSet.rate;
        $("#c-daily").value = calcSet.daily;
        $("#c-sell").value = calcSet.sell;
        $("#c-src").value = calcSet.src || "both";
        $("#c-margin").value = calcSet.margin == null ? "10" : calcSet.margin;
        for (const k of ["bonus", "focus", "premium", "avoid", "buyup"])
          $("#c-" + k).checked = !!calcSet[k];
      }
      function syncUI() {
        document
          .querySelectorAll("#views button")
          .forEach((b) => b.classList.toggle("on", b.dataset.view === view));
        $("#calcbar").hidden =
          view !== "calc" &&
          view !== "plan" &&
          view !== "stab" &&
          view !== "trip";
        $("#calchint").hidden = view !== "calc";
        $("#planbar").hidden = view !== "plan";
        $("#planhint").hidden = view !== "plan";
        $("#chkbar").hidden = view !== "chk";
        $("#chkhint").hidden = view !== "chk";
        $("#tripbar").hidden = view !== "trip";
        $("#triphint").hidden = view !== "trip";
        $("#stabbar").hidden = view !== "stab";
        $("#stabhint").hidden = view !== "stab";
        document.body.classList.toggle(
          "v-shared",
          view === "plan" || view === "stab" || view === "trip",
        );
        document.body.classList.toggle("v-trip", view === "trip");
        document.body.classList.toggle("v-plan", view === "plan");
        $("#tools").hidden = view !== "orders";
        const hasCraft = ["plan", "calc", "chk", "trip", "stab"].includes(view);
        const crafting = isCraft();
        if (crafting) ["#calchint", "#planhint", "#chkhint", "#triphint", "#stabhint"].forEach((q) => ($(q).hidden = true));
        const bar = $({ plan: "#planbar", trip: "#tripbar", stab: "#stabbar", chk: "#chkbar" }[view] || "#calcbar");
        const fields = ["#cr-on", "#cr-kind", "#cr-item", "#cr-fee"].map((q) => $(q).closest("label"));
        if (hasCraft) bar.prepend(...fields);
        else $("#craftbar").append(...fields);
        $("#cr-on").value = crafting ? "craft" : "refine";
        fields.slice(1).forEach((l) => (l.hidden = !crafting));
        $("#crafthint").hidden = !crafting;
        for (const v of ["calc", "plan", "chk", "trip", "stab"]) document.body.classList.toggle("cr-" + v, crafting && view === v);
        $("#cr-item").closest("label").hidden = !crafting || view !== "plan";
        $("#cr-fee").closest("label").hidden = !crafting || view === "chk";
        $("#n").value = String(nShow);
        togglePlanFields();
        const p = $("#pin");
        p.hidden = !pinned;
        p.innerHTML = pinned
          ? `<span class="chip">📌 ${esc(pinned.name || pinned.id)}</span><button class="chip" id="unpin">${tx("Kembali otomatis")}</button>`
          : "";
        if (pinned)
          $("#unpin").onclick = () => {
            pinned = null;
            syncUI();
            lastHTML = "";
            tick();
          };
      }
      $("#views").addEventListener("click", (e) => {
        const b = e.target.closest("button");
        if (!b) return;
        view = b.dataset.view;
        store.set("view", view);
        lastHTML = "";
        syncUI();
        tick();
      });
      function fillOxCities() {
        const cities = [
          "Thetford",
          "Lymhurst",
          "Bridgewatch",
          "Caerleon",
          "Martlock",
          "Fort Sterling",
          "Brecilien",
        ];
        for (const el of document.querySelectorAll(".ox-city"))
          if (!el.options.length)
            el.innerHTML = cities
              .map((c) => `<option>${esc(c)}</option>`)
              .join("");
      }
      const OX_DEF = { 6: 2237, 7: 2667, 8: 3200 }; // T4/T5 isi sendiri dari game
      let oxLoads = {};
      try {
        oxLoads = JSON.parse(store.get("oxLoads", "{}")) || {};
      } catch (e) {}
      const oxLoadOf = (t) => +(oxLoads[t] ?? OX_DEF[t] ?? 0) || 0;
      function applyMountCalc() {
        const t = planSet.mountTier;
        if (!t) return;
        const load = oxLoadOf(t),
          pie = +planSet.pie || 0,
          shoe = +planSet.shoeKg || 0;
        planSet.mount = String(Math.round(load * (1 + pie / 100) + shoe));
        $("#p-mount").value = planSet.mount;
      }
      function togglePlanFields() {
        $("#p-target").readOnly = planSet.autoFit === "1";
        for (const el of document.querySelectorAll(".ox-f"))
          el.hidden = planSet.oxOn !== "1";
        for (const el of document.querySelectorAll(".mt-f"))
          el.hidden = !planSet.mountTier;
        $("#p-mount").readOnly = !!planSet.mountTier;
        const t2 = planSet.tier === "2";
        $("#p-prevOwned-w").hidden = t2;
        $("#p-prevCost-w").hidden = t2;
      }

