      const SRV = [
        [/^Lokasi tidak diketahui$/, "Location unknown"],
        [
          /^Balok batu tidak punya versi enchant\.$/,
          "Stone blocks have no enchanted version.",
        ],
        [/^tier ox harus T3-T8$/, "Ox tier must be T3-T8"],
        [/^kota tidak dikenal$/, "Unknown city"],
        [/^id wajib$/, "id is required"],
        [
          /^Kapasitas trip harus lebih dari 0 \(isi Max Load mount\)\.$/,
          "Trip capacity must be above 0 (fill in the mount's Max Load).",
        ],
        [
          /^Travel Planner tidak melayani Caerleon: hanya antar kota kerajaan dan Brecilien\.$/,
          "The Travel Planner does not serve Caerleon: only royal cities and Brecilien.",
        ],
        [
          /^Ox sudah ada di kota yang Anda butuhkan: simpan saja\. Menjualnya lalu membeli lagi di kota yang sama hanya membuang selisih harga dan pajak\.$/,
          "The ox is already in the city you need: just keep it. Selling it and buying again in the same city only wastes the price difference and tax.",
        ],
        [
          /^Harga jual\/beli ulang ox belum lengkap, jadi opsi jual belum bisa dibandingkan\. Cari ox itu di Market \(lihat "Butuh order"\)\.$/,
          'The ox sell/rebuy price is incomplete, so the sell option can\'t be compared yet. Search for that ox in the Market (see "Needs orders").',
        ],
        [
          /^Order jual ox di (.+) yang terbaca hanya cukup untuk sebagian \((\d+) unit kurang\): biaya beli ulang bisa lebih tinggi\.$/,
          "The ox sell orders read in $1 only cover part of it ($2 units short): the rebuy cost may be higher.",
        ],
      ];
      const trSrv = (v) => {
        if (LANG !== "en") return v;
        if (typeof v === "string") {
          for (const [re, en] of SRV) if (re.test(v)) return v.replace(re, en);
          return v;
        }
        if (Array.isArray(v)) return v.map(trSrv);
        if (v && typeof v === "object")
          for (const k of Object.keys(v)) v[k] = trSrv(v[k]);
        return v;
      };
      const normI = (s) => s.replace(/\s+/g, " ").trim();
      // tx(key, args): key is the Indonesian source text; {0}.. are placeholders.
      function tx(k, a) {
        let s = k;
        if (LANG === "en") {
          const v = EN[normI(k)];
          if (v !== undefined) s = v;
        }
        return a ? s.replace(/\{(\d+)\}/g, (_, i) => String(a[+i])) : s;
      }
      // Translate the static HTML once (text nodes + a few attributes).
      function i18nStatic() {
        document.documentElement.lang = LANG;
        const b = document.getElementById("langbtn");
        if (b) b.textContent = LANG === "en" ? "ID" : "EN";
        if (b)
          b.title =
            LANG === "en" ? "Ganti ke Bahasa Indonesia" : "Switch to English";
        if (LANG !== "en") return;
        const w = document.createTreeWalker(
          document.body,
          NodeFilter.SHOW_TEXT,
        );
        let n;
        while ((n = w.nextNode())) {
          const p = n.parentNode && n.parentNode.nodeName;
          if (p === "SCRIPT" || p === "STYLE") continue;
          const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(n.nodeValue);
          const v = EN[normI(m[2])];
          if (v !== undefined) n.nodeValue = m[1] + v + m[3];
        }
        for (const el of document.querySelectorAll(
          "[placeholder],[title],[aria-label]",
        ))
          for (const a of ["placeholder", "title", "aria-label"]) {
            const x = el.getAttribute(a);
            if (x && EN[normI(x)] !== undefined)
              el.setAttribute(a, EN[normI(x)]);
          }
      }
      i18nStatic();
      const langbtn = document.getElementById("langbtn");
      if (langbtn)
        langbtn.addEventListener("click", () => {
          try {
            localStorage.setItem("lang", LANG === "en" ? "id" : "en");
          } catch (e) {}
          location.reload();
        });

      const $ = (s) => document.querySelector(s);
