      "use strict";
      const LANG = (() => {
        try {
          const s = localStorage.getItem("lang");
          if (s === "id" || s === "en") return s;
        } catch (e) {}
        return (navigator.language || "").toLowerCase().startsWith("id")
          ? "id"
          : "en";
      })();
      const LOC = LANG === "en" ? "en-US" : "id-ID";
      const DEC = LANG === "en" ? "." : ",";
      // Source language is Indonesian. EN maps normalized Indonesian text -> English.
      const EN = {
        "Porsi dari volume aman harian (%, 0 = tanpa batas porsi)":
          "Share of the safe daily volume (%, 0 = no share limit)",
        "Kepastian laku": "Sell certainty",
        Aman: "Safe",
        "Hati-hati": "Caution",
        Rawan: "Risky",
        "belum ada history penjualan": "no sales history yet",
        "muatan {0}% dari volume aman harian":
          "load is {0}% of the safe daily volume",
        "hanya {0} dari 7 hari ada penjualan": "only {0} of 7 days had sales",
        "harga 24 jam berayun {0}%": "24 h price swing {0}%",
        "data kota jual berumur {0} jam": "sell city data is {0} h old",
        "aman: {0} / hari": "safe: {0} / day",
        "Volume aman = persentil 25 dari terjual per hari selama 7 hari (hari tanpa penjualan dihitung 0). Dengan porsi {0}%, kota jual hanya diberi {0}% dari volume aman itu. Kepastian laku dinilai dari yang terburuk di antara: porsi volume (aman ≤ 30%, rawan > 60%), hari ada penjualan (aman ≥ 5 dari 7, rawan < 3), ayunan harga 24 jam (aman ≤ 15%, rawan > 35%), dan umur data kota jual (aman ≤ 6 jam, rawan > 24 jam). Uji dengan muatan kecil dulu.":
          "Safe volume = 25th percentile of items sold per day over 7 days (a day without sales counts as 0). With a {0}% share, the sell city is only given {0}% of that safe volume. Sell certainty is the worst of: volume share (safe ≤ 30%, risky > 60%), days with sales (safe ≥ 5 of 7, risky < 3), 24 h price swing (safe ≤ 15%, risky > 35%) and age of the sell city's data (safe ≤ 6 h, risky > 24 h). Test with a small load first.",
        "Harga jual": "Sell price",
        "Order sekarang": "Current orders",
        "Rata-rata history 1 hari": "History average, 1 day",
        "Rata-rata history 3 hari": "History average, 3 days",
        "Rata-rata history 7 hari": "History average, 7 days",
        "Rata-rata history 14 hari": "History average, 14 days",
        "jual: rata-rata history": "sold at history average",
        "memuat…": "loading…",
        "Daftar order": "Order list",
        "Kalkulator untung": "Profit calculator",
        "Rencana belanja": "Shopping plan",
        "Stabilitas margin": "Margin stability",
        "Cek history": "History check",
        Kota: "City",
        "Kota saya sekarang (otomatis)": "My current city (automatic)",
        "Semua kota (matriks)": "All cities (matrix)",
        "Jenis bahan": "Material type",
        Semua: "All",
        "Kayu → Papan": "Wood → Planks",
        "Bijih → Batang logam": "Ore → Metal bars",
        "Serat → Kain": "Fiber → Cloth",
        "Kulit mentah → Kulit": "Hide → Leather",
        "Batu → Balok batu": "Stone → Stone blocks",
        "Dianggap basi setelah (jam)": "Considered stale after (hours)",
        "Hanya yang perlu dicek": "Only items that need checking",
        "Periode yang dilihat": "Period viewed",
        "7 hari terakhir": "Last 7 days",
        "14 hari terakhir": "Last 14 days",
        "21 hari terakhir": "Last 21 days",
        "28 hari terakhir": "Last 28 days",
        "Lama kumpul bahan (hari)": "Material gathering time (days)",
        "Nama rencana (opsional)": "Plan name (optional)",
        "Enchant bahan": "Material enchant",
        "Target hasil refined (jumlah)": "Refined output target (quantity)",
        "Stok bahan mentah yang sudah dimiliki":
          "Raw material stock you already own",
        "Stok refined tier bawah yang sudah dimiliki":
          "Lower-tier refined stock you already own",
        "Modal per mentah (opsional) — ketik":
          "Capital per raw (optional) — type",
        "harga = jumlah": "price = quantity",
        ", Enter": ", Enter",
        "Modal per refined bawah (opsional) —":
          "Capital per lower refined (optional) —",
        "Max Load mount (kg, angka dari tooltip mount, opsional)":
          "Mount Max Load (kg, figure from the mount tooltip, optional)",
        "Kapasitas dasar karakter (kg)": "Base character capacity (kg)",
        "Berat perlengkapan terpasang (kg)": "Equipped gear weight (kg)",
        "Jumlah trip belanja": "Number of shopping trips",
        "Perkiraan pasang ulang order (turun harga)":
          "Estimated order relists (price drops)",
        "Sumber harga": "Price source",
        "Order, kosong pakai history": "Orders, history when empty",
        "Hanya order aktif": "Active orders only",
        "Hanya rata-rata history": "History average only",
        "Ox setelah pengantaran": "Ox after delivery",
        "Tidak dihitung": "Not counted",
        "Bandingkan jual ox vs Travel Planner":
          "Compare selling the ox vs Travel Planner",
        "Tier ox": "Ox tier",
        "Ox ada di (kota pengantaran)": "Ox is in (delivery city)",
        "Butuh ox lagi di": "Need an ox again in",
        "Jumlah ox": "Number of oxen",
        "Bobot item ox (kg)": "Ox item weight (kg)",
        "Jarak Travel Planner": "Travel Planner distance",
        "1 (kota kerajaan bersebelahan)": "1 (adjacent royal cities)",
        "2 (selain itu, atau lewat Brecilien)":
          "2 (otherwise, or via Brecilien)",
        "Biaya Planner dari game (opsional)":
          "Planner cost from the game (optional)",
        "Pengali server": "Server multiplier",
        "Faktor biaya item": "Item cost factor",
        "Waktu naik ox ke sana (menit, opsional)":
          "Time to ride the ox there (minutes, optional)",
        "Nilai waktu (silver / menit)": "Time value (silver / minute)",
        "Sumber bahan mentah": "Raw material source",
        "Hasil gather sendiri (dihargai harga jual terbaik)":
          "Own gathering (valued at the best selling price)",
        "Beli bahan di pasar (harga termurah)":
          "Buy materials on the market (cheapest price)",
        "Jumlah bahan mentah": "Raw material quantity",
        "Tarif station (silver / 100 nutrition)":
          "Station fee (silver / 100 nutrition)",
        "Bonus produksi harian": "Daily production bonus",
        "Tidak ada": "None",
        "Target untung minimum (%)": "Minimum profit target (%)",
        "Refine di kota bonus": "Refine in the bonus city",
        "Pakai focus": "Use focus",
        "Premium (pajak 4%, bukan 8%)": "Premium (4% tax, not 8%)",
        "Hindari Caerleon (hitung tanpa kota itu)":
          "Avoid Caerleon (calculate without that city)",
        "Mentah tier atas dibeli (opsi naik tier)":
          "Higher-tier raw is bought (tier-up option)",
        "Dua baris: order lalu history": "Two rows: orders, then history",
        "Satu baris: order, kosong pakai history":
          "One row: orders, history when empty",
        "Cara jual hasil": "How to sell the result",
        "Sell order di harga order jual terendah (+2,5% setup)":
          "Sell order at the lowest sell order price (+2.5% setup)",
        "Jual instan ke order beli tertinggi":
          "Instant sale to the highest buy order",
        "Harga diambil dari daftar order yang tampil (atau, bila order tidak terbaca karena terenkripsi, dari rata-rata history: buka grafik harga item di Market) saat Anda cari item di Market (order jual terendah dan order beli tertinggi per kota). Keliling kota dan cari item bahan mentah serta hasil refine-nya — tabel terisi sendiri. Klik baris untuk melihat rincian.":
          "Prices are taken from the order list shown (or, if orders can't be read because they're encrypted, from the history average: open the item's price chart in the Market) when you search for an item in the Market (lowest sell order and highest buy order per city). Travel between cities and search for the raw materials and their refined products — the table fills itself. Click a row to see the details.",
        "Harga dari": "Prices from",
        "hanyalah perkiraan konservatif: untuk":
          "are only a conservative estimate: for",
        beli: "buy",
        "dipakai yang lebih tinggi antara titik terbaru dan rata-rata 24 jam, untuk":
          "the higher of the latest point and the 24-hour average is used, for",
        jual: "sell",
        "yang lebih rendah (history tidak membedakan sisi jual dan beli). Order asli selalu didahulukan.":
          "the lower one (history doesn't distinguish the sell and buy sides). Real orders always take priority.",
        "Tiga pilihan per tier:": "Three options per tier:",
        "jual mentah": "sell raw",
        "refine lalu jual refined": "refine then sell the refined",
        "refine lalu dipakai membuat refined tier di atasnya":
          "refine then use it to make the next-tier refined",
        "(kolom “naik tier”; butuh juga harga bahan mentah dan refined satu tier di atasnya).":
          "(the “tier up” column; it also needs the prices of the raw material and of refined one tier above).",
        "Setiap rencana disimpan sendiri-sendiri (lihat daftar di bawah); buat rencana baru tanpa menimpa yang lama. Isi target dan stok yang sudah Anda kumpulkan. Tab ini menghitung dengan":
          "Each plan is saved separately (see the list below); create a new plan without overwriting the old one. Fill in the target and the stock you've already collected. This tab calculates with",
        "harga sekarang": "current prices",
        "apa yang masih harus dibeli,": "what's still to buy,",
        "harga tertinggi yang masih layak":
          "the highest price still worthwhile",
        "untuk tiap bahan, dan apakah menyelesaikan rencana masih lebih baik daripada menjual stok. Harga diambil dari order/history yang tertangkap — keliling kota dan cari bahan mentah, refined tier bawah, dan hasil refine-nya agar angkanya lengkap, lalu buka tab ini lagi tiap hari. Asumsi (station, return rate, pajak, cara jual, target untung) memakai pengaturan yang sama dengan Kalkulator. Isi":
          "for each material, and whether finishing the plan is still better than selling the stock. Prices come from the orders/history captured — travel between cities and search for raw materials, lower-tier refined, and their refined products so the figures are complete, then open this tab again every day. Assumptions (station, return rate, tax, selling method, profit target) use the same settings as the Calculator. Fill in",
        "kapasitas mount": "mount capacity",
        "bila ingin tahu berapa kali trip untuk mengangkut sisa belanja. Pilih":
          "if you want to know how many trips are needed to carry the remaining purchases. Choose",
        "bila Anda ingin tahu lebih murah mana setelah mengantar:":
          "if you want to know which is cheaper after delivering:",
        "menjual ox": "selling the ox",
        "di kota tujuan lalu membeli lagi di kota berikutnya,":
          "in the destination city and buying again in the next city,",
        "membawanya dengan Travel Planner": "taking it with the Travel Planner",
        ", atau naik sendiri. Biaya Planner di sana":
          ", or riding it yourself. The Planner cost there is",
        perkiraan: "an estimate",
        "(bobot item × 150 × faktor × pengali server × jarak); angka paling pasti adalah harga yang tampil di Travel Planner game, ketik di “Biaya Planner dari game”. Harga ox masuk saat Anda mencari":
          "(item weight × 150 × factor × server multiplier × distance); the most reliable figure is the price shown in the game's Travel Planner, type it into “Planner cost from the game”. Ox prices come in when you search for",
        "(dst.) di Market.": "(etc.) in the Market.",
        "Dihitung dari": "Calculated from the",
        "history harga harian": "daily price history",
        "yang tersimpan: margin refine dibangun ulang untuk tiap hari lalu dinilai seberapa konsisten. Ini menjawab “kalau hari ini untung, apakah besok masih untung?” dan “kalau saya butuh beberapa hari untuk mengumpulkan bahan, apakah masih untung?”. Data bertambah setiap kali Anda membuka":
          "stored: the refine margin is rebuilt for each day and then rated for consistency. This answers “if it's profitable today, will it still be tomorrow?” and “if I need several days to gather materials, is it still profitable?”. Data grows every time you open the",
        "grafik harga": "price chart",
        "item di game — pilih rentang waktu terpanjang, di beberapa kota, untuk bahan mentah, refined tier bawah, dan hasil refine-nya.":
          "of an item in the game — choose the longest time range, in several cities, for raw materials, lower-tier refined, and their refined products.",
        Menunjukkan: "Shows",
        "kapan terakhir Anda membuka grafik harga":
          "when you last opened the price chart",
        "tiap item di tiap kota.": "of each item in each city.",
        "Belum dicek": "Not checked",
        "= grafiknya belum pernah dibuka di kota itu;":
          "= its chart has never been opened in that city;",
        "⚠ basi": "⚠ stale",
        "= terakhir dibuka lebih lama dari batas jam di atas (atur sendiri);":
          "= last opened longer ago than the hour limit above (set it yourself);",
        "= masih baru. Pada pilihan": "= still fresh. With the option",
        "Kota saya sekarang": "My current city",
        ", daftar mengikuti kota tempat Anda berada di game, jadi begitu login di kota lain langsung terlihat item mana yang belum dicek. Membuka grafik harga sebuah item (rentang waktu mana pun) langsung mencatatnya, juga bila grafiknya kosong.":
          ", the list follows the city you're in within the game, so as soon as you log in elsewhere you can see which items haven't been checked. Opening an item's price chart (any time range) records it immediately, even if the chart is empty.",
        "Semua kota": "All cities",
        Tampilkan: "Show",
        "Memuat…": "Loading…",
        "Semua data hanya ada di komputer ini. Harga dalam silver. Di game, buka Market lalu cari item — daftar order dan kalkulator terisi otomatis.":
          "All data stays on this computer. Prices are in silver. In the game, open the Market and search for an item — the order list and calculator fill in automatically.",
        "kosong = otomatis, mis. Kain T5 ×100":
          "empty = automatic, e.g. Cloth T5 ×100",
        "mis. 98 = 999": "e.g. 98 = 999",
        "mis. 450 = 200": "e.g. 450 = 200",
        "mis. 1503": "e.g. 1503",
        "kosong = perkiraan": "empty = estimate",
        "Cari item (nama atau ID, mis. T4_BAG)…":
          "Search items (name or ID, e.g. T4_BAG)…",
        "belum ada data": "no data yet",
        "median {0} · {1} order": "median {0} · {1} orders",
        "Belum ada order untuk": "No orders yet for",
        ". Di game, buka Market {0} lalu cari item.":
          ". In the game, open the Market {0} and search for the item.",
        "Belum ada order item ini{0}.": "No orders for this item yet{0}.",
        "Salin ringkasan": "Copy summary",
        "{0}impas {1}": "{0}break-even {1}",
        "⚠ {0} berisiko → alternatif {1} #2:":
          "⚠ {0} is risky → alternative {1} #2:",
        "⚠ {0} berisiko — opsi {1} terbaik kedua:":
          "⚠ {0} is risky — second-best {1} option:",
        "{0} dibanding {1}": "{0} vs {1}",
        "⚠ {0} kota belum dicek": "⚠ {0} cities not checked yet",
        "⚠ hanya {0}/{1} unit yang terbukti ada (order + history)":
          "⚠ only {0}/{1} units proven available (orders + history)",
        "≈ {0}/{1} unit diperkirakan dari history":
          "≈ {0}/{1} units estimated from history",
        "≈ {0}/{1} unit dari history": "≈ {0}/{1} units from history",
        "⚠ Belum ada data harga jual di: {0} — cek dulu di Market sebelum membeli, mungkin ada yang lebih murah.":
          "⚠ No selling price data yet in: {0} — check the Market before buying, it may be cheaper there.",
        "{0} — harga rata-rata untuk {1} unit, kota yang bisa memenuhi jumlahnya didahulukan: {2}{3}":
          "{0} — average price for {1} units, cities that can fill the full amount come first: {2}{3}",
        "butuh order T{0}": "needs T{0} orders",
        "jadi T{0} · butuh ± {1} mentah T{2}":
          "becomes T{0} · needs ~{1} raw T{2}",
        "vs jual refined": "vs selling refined",
        "Batas beli {0}": "Buy limit {0}",
        "tidak bisa {0} positif di harga berapa pun":
          "cannot make a positive {0} at any price",
        "— harga jual hasilnya terlalu rendah dibanding bahan lain.":
          "— the selling price of the result is too low compared to other materials.",
        "{0} ≥ {1}% bila beli ≤": "{0} ≥ {1}% if bought at ≤",
        "target {0}% tidak tercapai di harga berapa pun ·":
          "target {0}% not reachable at any price ·",
        "impas di": "break-even at",
        ". Termurah sekarang": ". Cheapest now",
        "di {0} → {1}{2}": "in {0} → {1}{2}",
        "Opsi naik ke T{0}": "Option: move up to T{0}",
        ": butuh order": ": needs orders",
        "Opsi 3 — refine lalu naik ke T{0}":
          "Option 3 — refine, then move up to T{0}",
        ": 1 craft {0} =": ": 1 craft of {0} =",
        "(hasil refine Anda sendiri, tidak dibeli)":
          "(your own refine output, not bought)",
        "{0} refined T{1} → ± {2} craft T{3}, memakai ± {4}× {5}":
          "{0} refined T{1} → ~{2} crafts of T{3}, using ~{4}× {5}",
        "Biaya station T{0} {1} / craft · pendapatan bersih per refined T{2} {3}":
          "Station fee T{0} {1} / craft · net revenue per refined T{2} {3}",
        "1 refined T{0} dipakai sebagai bahan bernilai":
          "1 refined T{0} used as an ingredient is worth",
        "vs dijual langsung": "vs sold directly",
        "({0} per refined)": "({0} per refined)",
        "Total untuk {0} mentah: naik tier":
          "Total for {0} raw: moving up a tier",
        "· jual refined": "· selling refined",
        "(naik tier):": "(tier up):",
        "naik tier tidak menang di harga berapa pun":
          "tier up never wins at any price",
        "— jual mentah atau jual refined lebih baik.":
          "— selling raw or selling refined is better.",
        "masih untung ≥ {0}% bila beli ≤": "still profit ≥ {0}% if bought at ≤",
        batas: "limit",
        "{0}. Termurah sekarang": "{0}. Cheapest now",
        "⚠ pasar hanya punya {0} dari {1} unit":
          "⚠ the market only has {0} of {1} units",
        "{0}: kurang {1} dari {2} unit": "{0}: {1} short of {2} units",
        "⚠ Pasar tidak punya cukup bahan untuk rencana ini ({0}). Biaya dan untung di bawah terlalu optimis, karena unit yang kurang dihitung seharga order terakhir yang terbaca. Kurangi target atau cari bahan di kota lain.":
          "⚠ The market doesn't have enough material for this plan ({0}). The cost and profit below are too optimistic, because the missing units are priced at the last order read. Lower the target or look for the material in other cities.",
        "history: {0}": "history: {0}",
        "· 24 j {0}–{1}": "· 24 h {0}–{1}",
        "· rata-rata {0}": "· average {0}",
        "· {0} terjual · {1}": "· {0} sold · {1}",
        "24 j: {0}–{1} · rata-rata {2}": "24 h: {0}–{1} · average {2}",
        "· titik terbaru {0}": "· latest point {0}",
        "(order termurah {0})": "(cheapest order {0})",
        "rata-rata untuk {0} unit{1}": "average for {0} units{1}",
        "⚠ order yang terbaca hanya {0} dari {1} unit (game hanya membuka order Anda sendiri) dan kota ini belum punya history — sisanya dihitung di harga order terburuk, biaya nyata bisa berbeda. Buka grafik harga item ini di Market agar history terisi.":
          "⚠ only {0} of {1} units of orders were read (the game only opens your own orders) and this city has no history yet — the rest is priced at the worst order price, so the real cost may differ. Open this item's price chart in the Market to fill the history.",
        "≈ {0} dari {1} unit dihitung dari perkiraan history, karena game hanya membuka order Anda sendiri.":
          "≈ {0} of {1} units are estimated from history, because the game only opens your own orders.",
        "{0} di {1} ({2}, {3})": "{0} in {1} ({2}, {3})",
        "Resep 1 craft:": "Recipe for 1 craft:",
        "Return rate {0}% → bahan benar-benar terpakai {1}% dari resep. Dengan {2} mentah bisa ± {3} craft.":
          "Return rate {0}% → materials actually consumed are {1}% of the recipe. With {2} raw you can make ~{3} crafts.",
        "Biaya station {0} / craft · pendapatan bersih per refined {1} (setelah {2}% pajak/setup) · biaya bahan+station {3} / craft":
          "Station fee {0} / craft · net revenue per refined {1} (after {2}% tax/setup) · material + station cost {3} / craft",
        "Untung per craft {0} = {1} − {2}": "Profit per craft {0} = {1} − {2}",
        "— {0} berisiko, alternatif jual terbaik kedua:":
          "— {0} is risky, second-best selling alternative:",
        "(jual di {0}{1})": "(sell in {0}{1})",
        "{0}: belum ada yang untung / data belum lengkap":
          "{0}: nothing profitable yet / data incomplete",
        "Paling untung untuk {0} bahan mentah":
          "Most profitable for {0} raw materials",
        "Paling untung sekarang: {0} {1}{2}": "Most profitable now: {0} {1}{2}",
        "untuk {0} bahan mentah — jual hasilnya di":
          "for {0} raw materials — sell the result in",
        "Belum ada order tertangkap": "No orders captured yet",
        "Keliling kota dan cari item bahan mentah serta hasil refine-nya di Market. Setiap daftar order yang tampil langsung masuk ke tabel di bawah.":
          "Travel between cities and search for the raw materials and their refined products in the Market. Every order list that appears goes straight into the table below.",
        '{0} — atau datanya belum lengkap (lihat kolom "Butuh order").':
          '{0} — or the data is incomplete (see the "Needs orders" column).',
        "Kota bonus: {0} · return rate yang dipakai {1}% · jual: {2}{3}":
          "Bonus city: {0} · return rate used {1}% · selling: {2}{3}",
        Tier: "Tier",
        "Refined (jual terbaik)": "Refined (best sale)",
        "Refined tier bawah (beli)": "Lower-tier refined (buy)",
        "Untung / craft": "Profit / craft",
        "Refine ({0})": "Refine ({0})",
        "Refine → naik tier ({0})": "Refine → tier up ({0})",
        "Belum ada data: {0}.": "No data yet: {0}.",
        "tidak untung di harga berapa pun": "not profitable at any price",
        "target tidak tercapai": "target not reached",
        "impas {0}": "break-even {0}",
        "lebih {0}": "{0} more",
        "kurang {0} unit di pasar": "{0} units short in the market",
        "sekali craft: {0}": "all at once: {0}",
        "Angkutan mount": "Mount hauling",
        Isi: "Fill in",
        "Kapasitas mount (kg)": "Mount capacity (kg)",
        "di atas untuk melihat berapa kali trip yang dibutuhkan, dan berapa target refine yang masih muat dalam jumlah trip yang Anda mau.":
          "above to see how many trips are needed, and what refine target still fits in the number of trips you want.",
        "Bobot per buah: {0}": "Weight per item: {0}",
        kg: "kg",
        "· hasil {0}": "· result {0}",
        "kg. Kapasitas satu trip (mount + karakter − perlengkapan)":
          "kg. Capacity of one trip (mount + character − equipment)",
        "kg.": "kg.",
        "Tidak ada bahan yang perlu dibeli — semua sudah ada di stok.":
          "No materials need to be bought — everything is already in stock.",
        "Sisa belanja": "Remaining purchase",
        "{0} kg": "{0} kg",
        "{0} trip": "{0} trip(s)",
        "(muat dalam {0} trip yang Anda rencanakan)":
          "(fits in the {0} trip(s) you planned)",
        "(rencana Anda {0} trip — kurang {1} trip)":
          "(you planned {0} trip(s) — {1} more needed)",
        "Dalam {0} trip, seluruh target berapa pun muat (stok sudah menutup kebutuhan).":
          "In {0} trip(s), any target fits (your stock already covers the need).",
        "Dalam {0} trip, bahan untuk 1 hasil refine pun belum muat.":
          "In {0} trip(s), even the materials for 1 refined item don't fit.",
        "Tambah jumlah trip atau pakai mount yang lebih besar.":
          "Add more trips or use a bigger mount.",
        "Target terbesar yang bahannya muat dalam {0} trip:":
          "Largest target whose materials fit in {0} trip(s):",
        "(target sekarang {0}×).": "(current target {0}×).",
        "Pakai target {0}×": "Use target {0}×",
        "Kalau pakai {0}×, beli:": "At {0}×, buy:",
        "Hasil refine {0}× =": "Refined result {0}× =",
        "→ {0} trip untuk membawanya ke kota penjualan.":
          "→ {0} trip(s) to carry it to the selling city.",
        "Stok yang sudah Anda punya dianggap sudah ada di tangan. Yang dihitung hanya bobot — bila bahan dibeli di beberapa kota, tiap kota tetap perlu disinggahi.":
          "Stock you already have is treated as already in hand. Only weight is counted — if you buy materials in several cities, you still need to stop at each one.",
        "Angkutan mount · {0} trip belanja":
          "Mount hauling · {0} shopping trip(s)",
        "Kunci ulang": "Re-lock",
        "📌 {0} harga sekarang sebagai acuan":
          "📌 {0} current prices as a baseline",
        "Hapus acuan": "Remove baseline",
        "Kunci harga hari ini sebagai acuan. Hari berikutnya Anda langsung melihat berapa persen harga bahan dan hasil refine bergeser sejak rencana dibuat.":
          "Lock today's prices as a baseline. The next day you immediately see by what percent material and refine prices have shifted since the plan was made.",
        "Acuan yang tersimpan milik rencana lain (jenis/tier/enchant berbeda). Kunci ulang untuk rencana ini.":
          "The saved baseline belongs to another plan (different kind/tier/enchant). Re-lock for this plan.",
        "(beli termurah)": "(cheapest buy)",
        "(harga jual)": "(selling price)",
        "Dikunci {0}.": "Locked {0}.",
        Item: "Item",
        Acuan: "Baseline",
        Sekarang: "Now",
        Geser: "Shift",
        "Merah = bergeser merugikan Anda (bahan naik / hasil turun), hijau = menguntungkan. Bahan yang sudah lengkap tidak ditampilkan.":
          "Red = shift against you (materials up / result down), green = in your favour. Materials already complete are not shown.",
        "Belum ada harga yang bisa dibandingkan.": "No prices to compare yet.",
        "Pergeseran harga sejak rencana dibuat":
          "Price shift since the plan was made",
        "Batang logam": "Metal bar",
        "Balok batu": "Stone block",
        "Data kurang": "Not enough data",
        "✗ di atas impas": "✗ above break-even",
        "belum ada harga": "no price yet",
        "⚠ pasar kurang": "⚠ market short",
        "⚠ tipis": "⚠ thin",
        "✔ di bawah batas": "✔ under the limit",
        "menghitung…": "calculating…",
        Buka: "Open",
        Duplikat: "Duplicate",
        "Yakin hapus?": "Delete for sure?",
        "Rencana tersimpan ({0})": "Saved plans ({0})",
        Rencana: "Plan",
        "Sisa beli": "Left to buy",
        "Harga sekarang": "Current price",
        "Untung bila selesai": "Profit if finished",
        "Untung asli": "Real profit",
        simulasi: "simulated",
        perkiraan: "estimate",
        asli: "real",
        "sebagian simulasi": "partly simulated",
        "Tambahan dari refine": "Extra from refining",
        Keputusan: "Decision",
        "➕ Rencana baru": "➕ New plan",
        "Tiap rencana tersimpan sendiri di browser ini — membuat rencana baru tidak menimpa yang lama. Setelah semua hasilnya laku, hapus rencananya. Form di atas mengedit rencana yang sedang":
          "Each plan is saved separately in this browser — creating a new plan does not overwrite the old one. Once all of its output has sold, delete the plan. The form above edits the plan that is currently",
        dibuka: "open",
        "gagal memuat": "failed to load",
        "(history)": "(history)",
        "⚠ order hanya cukup untuk {0} dari {1}":
          "⚠ orders only cover {0} of {1}",
        "belum ada history": "no history yet",
        "data {0} hari lalu": "data from {0} day(s) ago",
        "/ hari": "/ day",
        "median {0} hari{1}": "median {0} day(s){1}",
        "target ≈ {0} hari penjualan": "target ≈ {0} days of sales",
        "hampir tak ada yang terjual": "almost nothing sells",
        "{0}% dari modal": "{0}% of capital",
        "harga sekarang sudah di bawahnya":
          "the current price is already below it",
        "masih bisa turun": "can still drop",
        "dipakai rencana": "used by the plan",
        "× pasang ulang": "× relist",
        ", untuk": ", for",
        "Jual {0} di kota mana (harga tertinggi dulu)":
          "Where to sell {0} (highest price first)",
        "Harga jual / unit": "Sell price / unit",
        "Terjual per hari": "Sold per day",
        "Untung kalau jual di sini": "Profit if sold here",
        "Harga terendah untuk margin {0}%{1}":
          "Lowest price for {0}% margin{1}",
        "= jumlah item yang laku per hari (median {0} hari terakhir dari history), bukan jumlah pembeli: Albion hanya mencatat item yang terjual. Harga mengikuti cara jual di pengaturan (instan: order beli tertinggi; sell order: order jual terendah). Untung dihitung seperti rencana: hasil jual bersih di kota itu − station − modal belanja{1}; “—” bila ada harga bahan yang belum lengkap.":
          "= number of items sold per day (median of the last {0} days of history), not the number of buyers: Albion only records items sold. The price follows the selling method in the settings (instant: highest buy order; sell order: lowest sell order). Profit is calculated like the plan: net sale proceeds in that city − station − shopping capital{1}; “—” when some material price is incomplete.",
        "Harga terendah untuk margin": "Lowest price for margin",
        "= harga jual per unit paling rendah di kota itu yang masih memberi margin target di pengaturan (untung dibanding modal, setelah pajak, dan setup fee bila sell order; margin 0 = impas). Berhenti menurunkan harga di angka itu; di bawahnya untung Anda kurang dari margin tersebut. Setelah order dipasang, pakai “Batas turun” di kartu Jual hasil.":
          "= the lowest selling price per unit in that city that still gives the target margin in the settings (profit relative to capital, after tax, and setup fee for sell orders; margin 0 = break-even). Stop lowering the price at that figure; below it your profit is less than that margin. After the order is placed, use the drop limit in the Sell card.",
        "bahan mentah": "raw material",
        "refined tier bawah": "lower-tier refined",
        "stok ≈ {0} hari penjualan": "stock ≈ {0} days of sales",
        "{0} / unit bersih": "{0} / unit net",
        "{0}% dari modal beli": "{0}% of purchase capital",
        "harga tertinggi": "highest price",
        "paling banyak terjual": "most sold",
        "Untung vs modal beli": "Profit vs purchase capital",
        "Isi “modal per unit” di form rencana untuk melihat untung dibanding harga beli.":
          "Fill in “capital per unit” in the plan form to see profit against the purchase price.",
        "Jual stok {0} ({1}, {2} unit) di kota mana — harga tertinggi dulu":
          "Where to sell {0} stock ({1}, {2} units) — highest price first",
        "Hasil jual semua stok": "Proceeds from selling all stock",
        "= item yang laku per hari di kota itu (median {0} hari terakhir dari history): makin besar, makin cepat stok Anda laku. Harga mengikuti cara jual di pengaturan (instan: order beli tertinggi; sell order: order jual terendah).":
          "= items sold per day in that city (median of the last {0} days of history): the bigger it is, the faster your stock sells. The price follows the selling method in the settings (instant: highest buy order; sell order: lowest sell order).",
        "Hasil jual": "Sale proceeds",
        "sudah dipotong pajak{0} (dan setup fee untuk sell order).{1}":
          "already has tax{0} deducted (and setup fee for sell orders).{1}",
        ", impas": ", break-even",
        "untung tipis": "thin profit",
        "data belum lengkap": "incomplete data",
        "Rencana {0}× {1}:": "Plan {0}× {1}:",
        "| {0}, selisih {1}": "| {0}, difference {1}",
        "| angkut {0} kg = {1} trip": "| haul {0} kg = {1} trip(s)",
        "Rencana belum bisa dihitung": "The plan can't be calculated yet",
        "Harga belum lengkap untuk menilai rencana":
          "Prices incomplete to assess the plan",
        "Bahan sudah lengkap — refine sekarang":
          "Materials complete — refine now",
        "Lanjutkan belanja — rencana masih untung":
          "Keep shopping — the plan is still profitable",
        "Bahan sudah lengkap — refine, untungnya tipis":
          "Materials complete — refine, profit is thin",
        "Masih untung, tapi tipis": "Still profitable, but thin",
        "Bahan lengkap, tapi refine tidak untung — lebih baik jual bahannya":
          "Materials complete, but refining isn't profitable — better to sell the materials",
        "Berhenti belanja — lebih baik jual stok sekarang":
          "Stop shopping — better to sell the stock now",
        "Tidak untung di harga sekarang — jangan mulai belanja":
          "Not profitable at current prices — don't start shopping",
        "Cari ini di Market (kota mana saja):":
          "Search for this in the Market (any city):",
        "(perkiraan history)": "(history estimate)",
        Target: "Target",
        "({0}) · return rate {1}% · station {2} / craft · dijual di":
          "({0}) · return rate {1}% · station {2} / craft · sold in",
        "{0} → bersih {1} per buah{2}": "{0} → net {1} per item{2}",
        "Selesaikan: hasil jual bersih {0} − station {1} − belanja sisa {2} =":
          "Finish: net sale proceeds {0} − station {1} − remaining purchases {2} =",
        "· atau jual stok sekarang:": "· or sell the stock now:",
        "→ selisih": "→ difference",
        "({0}% dari modal {1})": "({0}% of capital {1})",
        "Hasil jual bersih {0} − station {1} − belanja {2} =":
          "Net sale proceeds {0} − station {1} − purchases {2} =",
        "({0}% dari modal)": "({0}% of capital)",
        "Ruang gerak harga: hasil refine boleh turun":
          "Price room: the refined result may drop",
        "sebelum untungnya habis": "before the profit runs out",
        ", dan sisa belanja boleh naik":
          ", and the remaining purchases may rise",
        Dibanding: "Compared to",
        "modal stok Anda": "your stock capital",
        "— rugi bila dihitung dari harga beli awal, tetapi modal itu sudah keluar: menyelesaikan rencana tetap memperkecil kerugian dibanding menjual stok sekarang.":
          "— a loss when counted from the original purchase price, but that capital is already spent: finishing the plan still reduces the loss compared to selling the stock now.",
        "Tidak perlu menunggu target penuh: bahan yang sudah lengkap (mentah + refined tier bawah) bisa langsung di-refine per batch — biaya station dan return rate dihitung per craft, jadi memecah batch tidak menambah biaya.":
          "No need to wait for the full target: materials that are already complete (raw + lower-tier refined) can be refined right away in batches — the station fee and return rate are computed per craft, so splitting batches adds no cost.",
        "Harga jual stok belum tertangkap; stok dinilai dengan harga beli ulang (perkiraan). Cari item itu di Market untuk angka yang pasti.":
          "The selling price of the stock hasn't been captured yet; the stock is valued at the rebuy price (estimate). Search for that item in the Market for an exact figure.",
        "≈ sebagian harga berasal dari history (perkiraan konservatif).":
          "≈ some prices come from history (conservative estimate).",
        mentah: "raw",
        "Daftar belanja · {0}× {1}": "Shopping list · {0}× {1}",
        Bahan: "Material",
        "Butuh (bersih)": "Needed (net)",
        "Stok dipakai": "Stock used",
        "Harga termurah sekarang": "Cheapest price now",
        "Batas beli": "Buy limit",
        "Biaya sisa": "Remaining cost",
        Status: "Status",
        "Butuh (bersih) = resep × (1 − return rate), karena sebagian bahan kembali setelah craft. “Sekali craft” = jumlah yang harus ada di tangan bila seluruh target di-craft sekaligus.":
          "Needed (net) = recipe × (1 − return rate), because some materials come back after crafting. “All at once” = the amount that must be in hand if the whole target is crafted at once.",
        ": ≤ harga itu masih untung ≥ {0}% dari modal, “impas” = di atas itu rencana mulai rugi dibanding menjual stok.":
          ": ≤ that price still gives a profit ≥ {0}% of capital, “break-even” = above that the plan starts losing compared to selling the stock.",
        "Pengaturan belum lengkap": "Settings incomplete",
        "order beli": "buy order",
        "order jual": "sell order",
        "{0} {1} di {2}": "{0} {1} in {2}",
        "Jual {0} di {1}, beli lagi di {2}":
          "Sell {0} in {1}, buy again in {2}",
        "Bawa {0} dengan Travel Planner ke {1}":
          "Take {0} with the Travel Planner to {1}",
        "Naik {0} ke {1}": "Ride {0} to {1}",
        "Simpan {0}: sudah di {1}": "Keep {0}: already in {1}",
        "Opsi jual belum bisa dibandingkan":
          "Sell options can't be compared yet",
        "Lebih murah": "Cheaper by",
        "silver dibanding pilihan termurah berikutnya.":
          "silver than the next cheapest option.",
        "— butuh:": "— needs:",
        "⚠ Belum bisa dibandingkan penuh{0}.":
          "⚠ Can't be fully compared yet{0}.",
        "Butuh:": "Needs:",
        "Belum ada pilihan yang bisa dihitung":
          "No option can be calculated yet",
        "{0} Travel Planner tidak melayani Caerleon.":
          "{0} The Travel Planner does not serve Caerleon.",
        "Jual di {0}, beli di {1}{2}": "Sell in {0}, buy in {1}{2}",
        "Jual: {0}": "Sell: {0}",
        "Bersih setelah pajak:": "Net after tax:",
        "Beli ulang: {0} →": "Rebuy: {0} →",
        "— butuh": "— needs",
        "Jual:": "Sell:",
        "Beli ulang:": "Rebuy:",
        "Jual di {0}, beli di {1}": "Sell in {0}, buy in {1}",
        "Belum lengkap{0}.": "Incomplete{0}.",
        "Perkiraan rumus (jarak": "Formula estimate (distance",
        "); cek harga asli di game dan isi kolom “Biaya Planner dari game”.":
          "); check the real price in the game and fill in “Planner cost from the game”.",
        "Angka dari game.": "Figure from the game.",
        "Travel Planner{0}": "Travel Planner{0}",
        "Travel Planner": "Travel Planner",
        "Tidak tersedia: Planner tidak melayani Caerleon.":
          "Not available: the Planner does not serve Caerleon.",
        "Naik ox sendiri{0}": "Ride the ox yourself{0}",
        "Waktu yang Anda isi dikali nilai waktu. Risiko di jalan tidak ikut dihitung.":
          "The time you entered multiplied by the time value. Risk on the road is not counted.",
        "Biaya punya {0} ox di {1}": "Cost of having {0} ox in {1}",
        Pilihan: "Option",
        Rincian: "Details",
        "Biaya (silver)": "Cost (silver)",
        "Batas impas jual vs Planner (per ox)":
          "Break-even limit: selling vs Planner (per ox)",
        "Harga beli ulang di {0} (": "The rebuy price in {0} (",
        ") sudah di bawah biaya Planner per ox, jadi menjual tidak mungkin kalah dari Planner.":
          ") is already below the Planner cost per ox, so selling can't lose to the Planner.",
        "Menjual mengalahkan Planner bila harga jual ox di {0}":
          "Selling beats the Planner if the ox sell price in {0} is",
        "(sekarang {0}), atau bila beli ulang di {1}":
          "(now {0}), or if the rebuy in {1} is",
        "(sekarang {0}).": "(now {0}).",
        "Ox lebih murah di {0}: {1} (di {2}: {3}). Bila rute berikutnya bisa mulai dari sana, hitung ulang dengan kota itu.":
          "Ox is cheaper in {0}: {1} (in {2}: {3}). If the next route can start from there, recalculate with that city.",
        "Data history kurang": "Not enough history data",
        "Stabilitas margin: history belum cukup (buka grafik harga di game, lihat tab Stabilitas margin)":
          "Margin stability: not enough history (open the price chart in the game, then see the Margin stability tab)",
        "Margin refine lalu jual, {0} hari terakhir: median {1}%, untung di {2}% hari":
          "Refine-then-sell margin, last {0} days: median {1}%, profitable on {2}% of days",
        "History belum cukup. Buka": "Not enough history. Open the",
        "(rentang terpanjang) di game untuk:":
          "(longest range) in the game for:",
        "Hari yang harganya lengkap untuk ketiga item baru {0} (butuh minimal 5). Lengkapi history di kota yang sama.":
          "Days with complete prices for all three items: only {0} (at least 5 needed). Complete the history in the same city.",
        "beli:": "buy:",
        "· jual:": "· sell:",
        "dari {0} pasang hari": "from {0} day pairs",
        "median {0}% · terburuk {1}% ({2}×)": "median {0}% · worst {1}% ({2}×)",
        "{0}{1}{2} dari median · {3}": "{0}{1}{2} vs median · {3}",
        "{0} hari": "{0} day(s)",
        "Daftar nama item belum dimuat": "Item name list not loaded",
        "History disimpan dengan nomor item, jadi program butuh":
          "History is stored by item number, so the program needs",
        ". Jalankan": ". Run",
        "lalu mulai ulang program.": "and then restart the program.",
        "Belum ada history harga": "No price history yet",
        "Di game, buka Market lalu klik item (bahan mentah, refined, refined tier bawah) →":
          "In the game, open the Market and click an item (raw material, refined, lower-tier refined) →",
        ", dengan rentang waktu terpanjang. Ulangi di beberapa kota. Setiap grafik yang dibuka tersimpan di sini.":
          ", with the longest time range. Repeat in several cities. Every chart you open is saved here.",
        "Dari hari yang untung,": "Of the profitable days,",
        "masih untung keesokan harinya.": "were still profitable the next day.",
        "Beli dicicil {0} hari lalu jual: untung di":
          "Buy over {0} days then sell: profitable in",
        "percobaan.": "trials.",
        "Paling stabil: {0} (T{1}{2})": "Most stable: {0} (T{1}{2})",
        "Margin median": "Median margin",
        ", untung di": ", profitable on",
        "hari, 1 dari 5 hari terlemah masih {0}%. {1} {2}":
          "days, 1 of the 5 weakest days is still {0}%. {1} {2}",
        "Rute: beli {0}{1}, jual {2}. {3}": "Route: buy {0}{1}, sell {2}. {3}",
        "Belum ada tier yang stabil": "No stable tier yet",
        "Tier disebut": "A tier is called",
        "bila ≥ 90% harinya untung dan hari-hari terlemahnya masih mencapai target margin. Lengkapi history, atau longgarkan target margin di pengaturan.":
          "when ≥ 90% of its days are profitable and its weakest days still reach the target margin. Complete the history, or loosen the target margin in the settings.",
        "Setelah {0} hari": "After {0} day(s)",
        "= bahan dibeli merata selama {0} hari, hasil dijual sehari setelahnya, diuji di setiap awal hari yang ada datanya.":
          "= materials bought evenly over {0} days, the result sold the day after, tested at the start of every day that has data.",
        "Margin = (hasil jual bersih − biaya bahan − station) / biaya, per hari, dari harga":
          "Margin = (net sale proceeds − material cost − station) / cost, per day, from",
        transaksi: "transaction",
        "history (bukan order) dan kota yang tetap selama periode.":
          "prices in history (not orders) and a city that stays the same during the period.",
        "Hari lemah": "Weak day",
        "= 1 dari 5 hari margin-nya di bawah angka ini.":
          "= 1 of 5 days with a margin below this figure.",
        "Bertahan besok": "Holds tomorrow",
        "= dari hari yang untung, berapa % hari berikutnya masih untung. {0}⚠ pada hari terakhir = margin jauh di atas biasanya, jangan terkecoh. Hari terakhir bisa belum penuh.":
          "= of the profitable days, what % of the following days are still profitable. {0}⚠ on the last day = margin far above usual, don't be fooled. The last day may be incomplete.",
        "Hari untung": "Profitable days",
        "Hari terakhir": "Last day",
        "Terjual / hari": "Sold / day",
        Grafik: "Chart",
        Penilaian: "Rating",
        "⚠ basi ·": "⚠ stale ·",
        "Game belum menunjukkan Anda berada di sebuah kota, jadi semua kota ditampilkan.":
          "The game hasn't shown that you are in a city, so all cities are displayed.",
        "item perlu dicek history-nya": "items need their history checked",
        "semua item sudah dicek ✓": "all items checked ✓",
        "{0} belum pernah dicek · {1} dicek lebih dari {2} jam lalu · {3} masih baru (dalam {4} jam)":
          "{0} never checked · {1} checked more than {2} h ago · {3} still fresh (within {4} h)",
        "Ringkasan per kota": "Summary per city",
        "Basi (&gt; {0} j)": "Stale (&gt; {0} h)",
        Baru: "Fresh",
        "Bahan mentah": "Raw material",
        Refined: "Refined",
        "Semua item sudah dicek ✓": "All items checked ✓",
        "Tidak ada item yang belum dicek atau lebih lama dari {0} jam{1}.":
          "No items are unchecked or older than {0} h{1}.",
        "Menunggu game": "Waiting for the game",
        "Tidak menangkap": "Not capturing",
        "· paket {0} · tersimpan: {1} order · {2} titik history":
          "· packets {0} · stored: {1} orders · {2} history points",
        "Penangkap paket gagal: {0}": "Packet capture failed: {0}",
        Pastikan: "Make sure",
        Npcap: "Npcap",
        "terpasang (mode WinPcap API-compatible), lalu jalankan ulang program.":
          "is installed (WinPcap API-compatible mode), then restart the program.",
        "Belum ada adapter jaringan yang terbuka. Pastikan Npcap terpasang dan jaringan aktif.":
          "No network adapter is open yet. Make sure Npcap is installed and the network is active.",
        "Menunggu paket dari game… pastikan Albion Online berjalan.":
          "Waiting for packets from the game… make sure Albion Online is running.",
        "Opsional: taruh": "Optional: put",
        "items.txt": "items.txt",
        di: "in",
        "agar nama item tampil dan bisa dicari dengan nama (dibaca otomatis). Daftar order tetap berjalan tanpa file ini, tetapi harga dari history butuh file ini (history memakai nomor item).":
          "so item names are shown and searchable by name (read automatically). The order list still works without this file, but prices from history need it (history uses item numbers).",
        "Tidak bisa menghubungi program (": "Can't reach the program (",
        "Kembali otomatis": "Back to automatic",
        Total: "Total",
        "unit · rata-rata": "units · average",
        "isi stok": "fill stock",
        "hapus semua": "clear all",
        "Tidak terbaca:": "Unreadable:",
        "— tulis harga = jumlah": "— write price = quantity",
        "✔ stok diisi": "✔ stock filled",
        "(salinan)": "(copy)",
        "Tersalin ✓": "Copied ✓",
        "Tidak ada item tersimpan yang cocok": "No saved item matches",
        "baru saja": "just now",
        "dtk lalu": "s ago",
        "mnt lalu": "min ago",
        "jam lalu": "h ago",
        "hari lalu": "d ago",
        "Belum ada order. Di game, buka":
          "No orders yet. In the game, open the",
        "lalu cari item — daftar order muncul di sini otomatis.":
          "and search for an item — the order list appears here automatically.",
        "Dijual (order jual)": "For sale (sell orders)",
        "Dicari (order beli)": "Wanted (buy orders)",
        "beli ≤": "buy ≤",
        "≈ perkiraan history ·": "≈ history estimate ·",
        ", 24 j": ", 24 h",
        ", termurah": ", cheapest",
        "Refine, jual": "Refine, sell",
        "Refine → naik T": "Refine → up to T",
        "Jual mentah": "Sell raw",
        "≈ sebagian dari history": "≈ partly from history",
        "refine lalu naik ke T": "refine, then up to T",
        "refine lalu jual": "refine, then sell",
        selisih: "difference",
        untung: "profit",
        "✔ aman": "✔ safe",
        "⚠ masih": "⚠ still",
        ", tipis": ", thin",
        "(dihargai harga jual terbaiknya setelah pajak, sebagai biaya peluang)":
          "(valued at its best selling price after tax, as an opportunity cost)",
        "Mentah T": "Raw T",
        "(dibeli termurah, tanpa pajak)": "(bought at the cheapest, no tax)",
        "(dijual terbaik)": "(best sale)",
        "order beli tertinggi": "highest buy order",
        "order jual terendah": "lowest sell order",
        "lebih baik dipakai naik tier": "better used to tier up",
        "lebih baik dijual sebagai refined": "better sold as refined",
        "biaya beli": "buy cost",
        "mentah T": "raw T",
        "⚠ masih menang, tipis": "⚠ still winning, thin",
        "✗ di atas batas": "✗ above the limit",
        "(ruang naik harga": "(room for price increase",
        "perkiraan dari history,": "estimated from history,",
        "Mentah (dijual,": "Raw (sold,",
        "Mentah (dibeli, order jual termurah)":
          "Raw (bought, cheapest sell order)",
        "Refined (dijual,": "Refined (sold,",
        "Refined tier bawah (dibeli, order jual termurah)":
          "Lower-tier refined (bought, cheapest sell order)",
        "Perbandingan kota — beli": "City comparison — buy",
        "Belum ada history (buka grafik harga item di Market):":
          "No history yet (open the item's price chart in the Market):",
        "Butuh order:": "Needs orders:",
        "Yang masih dibutuhkan (buka di Market, kota mana saja):":
          "Still needed (open in the Market, any city):",
        "→ naik T": "→ up to T",
        "Dari order": "From orders",
        "Dari history": "From history",
        "→ naik ke T": "→ up to T",
        "lalu pakai untuk membuat T": "then use it to make T",
        ", lebih untung daripada jual mentah":
          ", more profitable than selling raw",
        ", untung bersih": ", net profit",
        "Refine lebih untung daripada jual mentah":
          "Refining is more profitable than selling raw",
        "Untung bersih": "Net profit",
        "Belum ada tier yang lebih untung di-refine":
          "No tier is more profitable refined yet",
        "Belum ada tier yang untung": "No profitable tier yet",
        "Dari harga yang sudah tertangkap, jual mentah langsung lebih baik":
          "From the prices captured so far, selling raw directly is better",
        "Dari harga yang sudah tertangkap, refine merugi":
          "From the prices captured so far, refining loses money",
        "instan ke order beli tertinggi": "instant to the highest buy order",
        "sell order di harga order jual terendah":
          "sell order at the lowest sell order price",
        "tanpa Caerleon": "without Caerleon",
        "Mentah (jual terbaik)": "Raw (best sale)",
        "Mentah (beli termurah)": "Raw (cheapest buy)",
        "Selisih refine": "Refine difference",
        "Selisih naik tier": "Tier-up difference",
        "Untung naik tier": "Tier-up profit",
        "Jenis bahan tidak dikenal.": "Unknown material type.",
        "Tier harus antara T2 dan T8.": "Tier must be between T2 and T8.",
        "Target minimal 1.": "Target must be at least 1.",
        "Versi enchant baru ada mulai T4 dan tidak ada untuk balok batu. Ubah “Enchant bahan” atau tier-nya.":
          "The new enchant version exists from T4 onward and not for stone blocks. Change “Material enchant” or the tier.",
        "✗ tidak untung": "✗ not profitable",
        "(dibeli)": "(bought)",
        "(dijual,": "(sold,",
        "terbaik)": "best)",
        Kunci: "Lock",
        Papan: "Planks",
        Kain: "Cloth",
        Kulit: "Leather",
        Lanjut: "Continue",
        Tipis: "Thin",
        Berhenti: "Stop",
        Hapus: "Delete",
        Rugi: "Loss",
        Untung: "Profit",
        Termurah: "Cheapest",
        Stabil: "Stable",
        Cukup: "Adequate",
        Berisiko: "Risky",
        Menangkap: "Capturing",
        lengkap: "complete",
        lanjut: "continue",
        berhenti: "stop",
        "Muatan trip": "Trip load",
        "Tier terendah": "Lowest tier",
        "Tier tertinggi": "Highest tier",
        "Modal (silver, kosong = tanpa batas)":
          "Capital (silver, empty = no limit)",
        "Maksimal hari penjualan per kota": "Max days of sales per city",
        "Kota beli": "Buy city",
        "Kota jual": "Sell city",
        "Otomatis (terbaik)": "Automatic (best)",
        "Mencari apa yang paling banyak menghasilkan silver dalam satu kali trip. Bahan berbeda bobotnya (T8 sekitar 5× T4), jadi yang dibandingkan adalah untung per kg: muatan diisi dari untung per kg tertinggi sampai penuh. Jumlah yang dibawa juga dibatasi stok order di kota beli, order beli di kota jual, hari penjualan (terjual per hari × batas hari di atas), dan modal. Tiga jenis muatan: jual mentah, jual refined, dan refine lalu jual (bahan dibeli sebesar resep × (1 − return rate), dan bobot yang dihitung adalah bobot bahan yang dibeli, bukan hasilnya). Harga memakai pengaturan yang sama dengan Kalkulator (pajak, cara jual, station, return rate); bahan selalu dibeli.":
          "Finds what earns the most silver in a single trip. Materials differ in weight (T8 is about 5× T4), so what is compared is profit per kg: the load is filled starting from the highest profit per kg until it is full. The amount carried is also limited by order stock in the buy city, buy orders in the sell city, days of sales (sold per day × the day limit above), and capital. Three kinds of cargo: sell raw, sell refined, and refine then sell (materials are bought as recipe × (1 − return rate), and the weight counted is that of the bought materials, not of the result). Prices use the same settings as the Calculator (tax, selling method, station, return rate); materials are always bought.",
        Mentah: "Raw",
        "Refine lalu jual": "Refine, then sell",
        "muatan penuh": "load full",
        "stok di kota beli": "stock in the buy city",
        "order beli di kota jual": "buy orders in the sell city",
        "terjual per hari": "sold per day",
        "modal habis": "out of capital",
        "beli {0} × {1}": "buy {0} × {1}",
        craft: "crafts",
        "≈ sebagian harga dari history": "≈ some prices from history",
        "⚠ order tidak cukup untuk semua": "⚠ the book can't cover every unit",
        hari: "day(s)",
        "Muatan trip belum bisa dihitung":
          "The trip load can't be calculated yet",
        "Belum ada harga untuk dibandingkan": "No prices to compare yet",
        "Cari bahan mentah dan refined di Market (beberapa kota) supaya harganya tertangkap, lalu buka tab ini lagi.":
          "Search for the raw and refined materials in the Market (in several cities) so their prices are captured, then open this tab again.",
        "Tidak ada muatan yang untung di harga sekarang":
          "No cargo is profitable at the current prices",
        "Coba kota lain, tier lain, atau kurangi pembatas (modal, hari penjualan).":
          "Try other cities, other tiers, or relax the limits (capital, days of sales).",
        "Muatan campuran terbaik: beli di {0} → jual di {1}":
          "Best mixed load: buy in {0} → sell in {1}",
        "Untung {0} · modal {1} · bobot {2} dari {3} kg ({4}%) · {5} per kg":
          "Profit {0} · capital {1} · weight {2} of {3} kg ({4}%) · {5} per kg",
        Jumlah: "Quantity",
        "Bobot (kg)": "Weight (kg)",
        Modal: "Capital",
        "Hasil jual bersih": "Net sale proceeds",
        "Untung / kg": "Profit / kg",
        "Dibatasi oleh": "Limited by",
        Rute: "Route",
        "Rute lain yang layak": "Other worthwhile routes",
        "Beli di": "Buy in",
        "Jual di": "Sell in",
        "Jumlah jenis": "Lines",
        "Peringkat: untung terbesar per satu kali trip (tiap barang di rute terbaiknya sendiri)":
          "Ranking: biggest profit per single trip (each cargo on its own best route)",
        "Untung per kg = untung per unit ÷ bobot per unit. Jumlah yang dibawa = yang terkecil dari muatan, stok kota beli, order beli kota jual, terjual per hari × {0} hari, dan modal. Harga dihitung untuk jumlah muatan penuh, jadi agak konservatif; muatan campuran dihitung ulang sesuai jumlah akhir.":
          "Profit per kg = profit per unit ÷ weight per unit. The amount carried = the smallest of the load, stock in the buy city, buy orders in the sell city, sold per day × {0} day(s), and capital. Prices are quoted for a full load, so they are a little conservative; the mixed load is recalculated for the final amounts.",
      };
      // Messages that come from the Go side (still Indonesian): [regex, English]
