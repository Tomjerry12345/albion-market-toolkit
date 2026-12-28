      /* ---------- pencarian ---------- */
      let sTimer = null;
      $("#q").addEventListener("input", () => {
        clearTimeout(sTimer);
        sTimer = setTimeout(async () => {
          const q = $("#q").value.trim(),
            dd = $("#dd");
          if (!q) {
            dd.hidden = true;
            return;
          }
          try {
            const hits = await api(
              "/api/search?q=" + encodeURIComponent(q) + cityQS(),
            );
            dd.innerHTML = hits.length
              ? hits
                  .map(
                    (h) =>
                      `<button data-id="${esc(h.id)}" data-name="${esc(h.name)}">${esc(h.name || h.id)}<br><small>${esc(h.id)} · ${ago(h.lastSeen)}</small></button>`,
                  )
                  .join("")
              : "<button disabled>" +
                tx("Tidak ada item tersimpan yang cocok") +
                (city ? " di " + esc(city) : "") +
                "</button>";
            dd.hidden = false;
          } catch (e) {
            dd.hidden = true;
          }
        }, 200);
      });
      $("#dd").addEventListener("click", (e) => {
        const b = e.target.closest("button[data-id]");
        if (!b) return;
        pinned = { id: b.dataset.id, name: b.dataset.name };
        $("#dd").hidden = true;
        $("#q").value = "";
        lastHTML = "";
        syncUI();
        tick();
      });
      document.addEventListener("click", (e) => {
        if (!e.target.closest(".searchbox")) $("#dd").hidden = true;
      });

