      function syncStabUI() {
        $("#s-fam").value = stabSet.fam;
        $("#s-days").value = stabSet.days;
        $("#s-hold").value = stabSet.hold;
      }
      function syncChkUI() {
        $("#k-city").value = chkSet.city;
        $("#k-fam").value = chkSet.fam;
        $("#k-ench").value = chkSet.ench;
        $("#k-hours").value = chkSet.hours;
        $("#k-only").checked = !!chkSet.only;
      }
      let kTimer = null;
      function onChkInput() {
        chkSet.city = $("#k-city").value;
        chkSet.fam = $("#k-fam").value;
        chkSet.ench = $("#k-ench").value;
        chkSet.hours = $("#k-hours").value;
        chkSet.only = $("#k-only").checked;
        store.set("chk", JSON.stringify(chkSet));
        clearTimeout(kTimer);
        kTimer = setTimeout(() => {
          lastHTML = "";
          tick();
        }, 250);
      }
      $("#chkbar").addEventListener("input", onChkInput);
      $("#chkbar").addEventListener("change", onChkInput);
      let stTimer = null;
      function onStabInput() {
        stabSet.fam = $("#s-fam").value;
        stabSet.days = $("#s-days").value;
        stabSet.hold = $("#s-hold").value;
        store.set("stab", JSON.stringify(stabSet));
        clearTimeout(stTimer);
        stTimer = setTimeout(() => {
          lastHTML = "";
          tick();
        }, 250);
      }
      $("#tripbar").addEventListener("input", onTripInput);
      $("#tripbar").addEventListener("change", onTripInput);
      $("#stabbar").addEventListener("input", onStabInput);
      $("#stabbar").addEventListener("change", onStabInput);
      let pTimer = null;
      function onPlanInput(e) {
        const id = e && e.target ? e.target.id : "";
        for (const k of PLAN_KEYS) planSet[k] = $("#p-" + k).value;
        planSet.autoFit = $("#p-autoFit").checked ? "1" : "0";
        if (planSet.mountTier) {
          if (id === "p-mountTier") {
            $("#p-oxLoad").value = oxLoadOf(planSet.mountTier) || "";
          } else if (id === "p-oxLoad") {
            const v = parseFloat($("#p-oxLoad").value);
            if (!isNaN(v) && v >= 0) {
              oxLoads[planSet.mountTier] = v;
              store.set("oxLoads", JSON.stringify(oxLoads));
            }
          }
          applyMountCalc();
        }
        savePlans();
        togglePlanFields();
        clearTimeout(pTimer);
        pTimer = setTimeout(() => {
          lastHTML = "";
          tick();
        }, 250);
      }
      $("#planbar").addEventListener("input", onPlanInput);
      $("#planbar").addEventListener("change", onPlanInput);
      for (const { el } of MOVED)
        for (const type of ["input", "change"])
          el.addEventListener(type, (e) => {
            if ($("#planbar").contains(el)) return; // #planbar handles it
            if (type === "change" && e.target.tagName === "SELECT") e.target.blur();
            if (type === "change") lastHTML = "";
            onPlanInput(e);
          });
      for (const { el } of MOVED)
        el.addEventListener("keydown", (e) => {
          if (e.key === "Enter") setTimeout(() => { lastHTML = ""; tick(); });
        });
      $("#view").addEventListener("click", (e) => {
        const b = e.target.closest("button[data-act]");
        if (!b || view !== "plan") return;
        const act = b.dataset.act,
          id = b.dataset.id;
        if (act === "plan-clear") planSet.ref = null;
        else if (act === "plan-lock" && lastPlan)
          planSet.ref = Object.assign(
            { sig: planSig(), at: Math.floor(Date.now() / 1000) },
            planNow(lastPlan),
          );
        else if (act === "plan-fit") {
          planSet.target = String(+b.dataset.n || 1);
          syncPlanUI();
        } else if (act === "plan-new") {
          const x = newPlan();
          plans.push(x);
          openPlan(x.id);
        } else if (act === "plan-open") openPlan(id);
        else if (act === "plan-dup") {
          const i = plans.findIndex((y) => y.id === id);
          if (i >= 0) {
            const x = Object.assign({}, plans[i], {
              id: newPlanId(),
              ref: null,
              name: planLabel(plans[i]) + (" " + tx("(salinan)")),
            });
            plans.splice(i + 1, 0, x);
            openPlan(x.id);
          }
        } else if (act === "plan-del") {
          if (delArm && delArm.id === id && Date.now() < delArm.until) {
            removePlan(id);
            delArm = null;
          } else delArm = { id, until: Date.now() + 4000 };
        }
        savePlans();
        lastHTML = "";
        tick();
      });
      let cTimer = null;
      function onCalcInput() {
        calcSet.gather = $("#c-gather").value;
        calcSet.qty = $("#c-qty").value;
        calcSet.ench = $("#c-ench").value;
        calcSet.fam = $("#c-fam").value;
        calcSet.rate = $("#c-rate").value;
        calcSet.daily = $("#c-daily").value;
        calcSet.sell = $("#c-sell").value;
        calcSet.src = $("#c-src").value;
        calcSet.margin = $("#c-margin").value;
        for (const k of ["bonus", "focus", "premium", "avoid", "buyup"])
          calcSet[k] = $("#c-" + k).checked;
        store.set("calc", JSON.stringify(calcSet));
        clearTimeout(cTimer);
        cTimer = setTimeout(() => {
          lastHTML = "";
          tick();
        }, 250);
      }
      $("#calcbar").addEventListener("input", onCalcInput);
      $("#calcbar").addEventListener("change", onCalcInput);
      $("#view").addEventListener("click", (e) => {
        const tr = e.target.closest("tr.data");
        if (!tr || view !== "calc") return;
        const k = tr.dataset.key;
        if (calcOpen.has(k)) calcOpen.delete(k);
        else calcOpen.add(k);
        lastHTML = "";
        tick();
      });
      $("#n").addEventListener("change", (e) => {
        nShow = parseInt(e.target.value, 10) || 5;
        store.set("n", String(nShow));
        lastHTML = "";
        tick();
      });
      $("#view").addEventListener("click", async (e) => {
        const b = e.target.closest(".copy");
        if (!b) return;
        const text = b.dataset.text;
        try {
          await navigator.clipboard.writeText(text);
        } catch (err) {
          const t = document.createElement("textarea");
          t.value = text;
          document.body.appendChild(t);
          t.select();
          document.execCommand("copy");
          t.remove();
        }
        const old = b.textContent;
        b.textContent = tx("Tersalin ✓");
        setTimeout(() => (b.textContent = old), 1200);
      });
      $("#city").addEventListener("change", (e) => {
        city = e.target.value;
        store.set("city", city);
        lastHTML = "";
        tick();
      });

