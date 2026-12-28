      let view = store.get("view", "orders"); // 'orders' | 'calc' | 'plan'
      if (
        view !== "calc" &&
        view !== "plan" &&
        view !== "stab" &&
        view !== "trip" &&
        view !== "chk"
      )
        view = "orders";
      const craftMode = {};
      for (const v of ["plan", "calc", "chk", "trip", "stab"]) craftMode[v] = store.get("mode-" + v, "refine");
      const isCraft = () => craftMode[view] === "craft";
      let nShow = parseInt(store.get("n", "5"), 10) || 5;
      let calcOpen = new Set(); // baris kalkulator yang rinciannya dibuka
      let force = false;
      const CALC_DEF = {
        gather: "1",
        qty: "100",
        ench: "0",
        fam: "",
        rate: "300",
        daily: "0",
        bonus: true,
        focus: false,
        premium: true,
        avoid: false,
        buyup: false,
        sell: "order",
        src: "both",
        margin: "10",
      };
      let calcSet = Object.assign({}, CALC_DEF);
      try {
        Object.assign(calcSet, JSON.parse(store.get("calc", "{}")));
      } catch (e) {}
      const PLAN_DEF = {
        name: "",
        fam: "fiber",
        tier: "5",
        ench: "0",
        target: "100",
        rawOwned: "0",
        prevOwned: "0",
        bought: "0",
        boughtCost: "0",
        rawCost: "",
        prevCost: "",
        mount: "",
        mountTier: "",
        pie: "0",
        shoeKg: "",
        baseKg: "50",
        gearKg: "0",
        trips: "1",
        relists: "0",
        src: "auto",
        oxOn: "0",
        oxTier: "4",
        oxAt: "Bridgewatch",
        oxNext: "Lymhurst",
        oxQty: "1",
        oxKg: "15.8",
        oxDist: "2",
        oxTp: "",
        oxMult: "1",
        oxFactor: "1",
        oxRide: "",
        oxSilver: "",
      };
      const newPlanId = () =>
        "p" + Date.now().toString(36) + Math.random().toString(36).slice(2, 6);
      const newPlan = (over) =>
        Object.assign({ id: newPlanId(), ref: null }, PLAN_DEF, over || {});
      let plans = []; // semua rencana belanja yang tersimpan di browser ini
      try {
        plans = JSON.parse(store.get("plans", "[]"));
      } catch (e) {}
      if (!Array.isArray(plans)) plans = [];
      plans = plans
        .filter((x) => x && x.id)
        .map((x) => Object.assign(newPlan(), x));
      if (!plans.length) {
        // dari versi lama yang hanya menyimpan satu rencana
        let old = {},
          ref = null;
        try {
          old = JSON.parse(store.get("plan", "{}")) || {};
        } catch (e) {}
        try {
          ref = JSON.parse(store.get("planref", "null"));
        } catch (e) {}
        plans = [
          newPlan(
            Object.assign({}, old, {
              ref: ref,
              ench: String(
                ref && ref.sig ? ref.sig.split(":")[2] : calcSet.ench,
              ),
            }),
          ),
        ];
      }
      let planSet =
        plans.find((x) => x.id === store.get("planActive", "")) || plans[0]; // rencana yang sedang dibuka
      function savePlans() {
        store.set("plans", JSON.stringify(plans));
        store.set("planActive", planSet.id);
      }
      savePlans();
      let tripSet = {
        fam: "",
        min: "2",
        max: "8",
        mount: "",
        base: "50",
        gear: "0",
        budget: "",
        days: "1",
        from: "",
        to: "",
        src: "auto",
        avg: "0",
        share: "25",
      };
      try {
        Object.assign(tripSet, JSON.parse(store.get("trip", "{}")));
      } catch (e) {}
      let stabSet = { fam: "", days: "14", hold: "3" };
      try {
        Object.assign(stabSet, JSON.parse(store.get("stab", "{}")));
      } catch (e) {}
      let chkSet = {
        city: "auto",
        fam: "",
        ench: "0",
        hours: "3",
        only: false,
      };
      try {
        Object.assign(chkSet, JSON.parse(store.get("chk", "{}")));
      } catch (e) {}
      let lastPlan = null; // hasil /api/plan terakhir (untuk tombol kunci acuan)
      let city = store.get("city", ""); // '' = semua kota
      let cityKey = "";
      let pinned = null; // {id, name}
      let lastHTML = "";
      let busy = false;
      // the shopping plan asks for market data every few seconds, and at once after anything the user does
      let dirty = true, planAt = 0;
      for (const type of ["input", "change", "click", "keydown"])
        document.addEventListener(type, () => (dirty = true), true);

      function ago(sec) {
        if (!sec) return "—";
        const d = Math.max(0, Math.round(Date.now() / 1000 - sec));
        if (d < 5) return tx("baru saja");
        if (d < 60) return d + (" " + tx("dtk lalu"));
        if (d < 3600) return Math.round(d / 60) + (" " + tx("mnt lalu"));
        if (d < 86400) return Math.round(d / 3600) + (" " + tx("jam lalu"));
        return Math.round(d / 86400) + (" " + tx("hari lalu"));
      }
      async function api(path) {
        const r = await fetch(path, { cache: "no-store" });
        if (!r.ok) throw new Error(path + " → " + r.status);
        return trSrv(await r.json());
      }
      function title(it) {
        return it.name
          ? `<h2>${esc(it.name)}</h2><div class="sub">${esc(it.id)}</div>`
          : `<h2>${esc(it.id)}</h2>`;
      }
