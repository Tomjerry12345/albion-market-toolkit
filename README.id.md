# Albion Market Toolkit

> [English](README.md) · Bahasa Indonesia

Toolkit **lokal** untuk pedagang **[Albion Online](https://albiononline.com)**. Aplikasi ini membaca
data pasar yang memang sudah diterima game Anda, menyimpannya di file SQLite di PC Anda, lalu membantu
memutuskan apa yang digathering, di-refining, dibeli, dan dijual. **Tanpa akun, tanpa server, tanpa
upload**: aplikasi tidak membuat koneksi jaringan, dan halaman webnya hanya di `127.0.0.1`.

## Fitur

| Tab                   | Fungsi                                                                                                                                                                                                                                                                                                                                                                                       |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Daftar order**      | Order beli/jual saat ini per kota, tertangkap saat Anda membuka market di game.                                                                                                                                                                                                                                                                                                              |
| **Kalkulator untung** | Untung gathering dan refining per tier, dengan harga dari order atau history.                                                                                                                                                                                                                                                                                                                |
| **Rencana belanja**   | Berapa yang dibeli, beli di mana, dan jual hasil refined di mana (terjual per hari, untung, margin). Kalau rencana belum lengkap atau tidak layak, tampil juga kota terbaik untuk menjual stok mentah yang sudah Anda punya.                                                                                                                                                                 |
| **Muatan trip**       | Apa yang paling banyak menghasilkan silver dalam **satu kali trip** dengan kapasitas terbatas. Bobot tiap bahan beda, jadi muatan diurutkan dari untung per kg; menampilkan tiap barang di rute terbaiknya sendiri dan muatan campuran untuk rute terbaik (dibatasi bobot, stok, permintaan kota jual, hari penjualan, dan modal). Mencakup jual mentah, jual refined, dan refine lalu jual. Ada pilihan harga jual dari rata-rata history, porsi dari volume aman harian (persentil 25 selama 7 hari), dan badge **Kepastian laku** (Aman / Hati-hati / Rawan). |
| **Stabilitas margin** | Seberapa stabil margin beberapa hari terakhir.                                                                                                                                                                                                                                                                                                                                               |
| **Cek history**       | Item mana yang punya history, dan mana yang tidak ada di `items.txt`.                                                                                                                                                                                                                                                                                                                        |

## Bahasa

Halaman web tersedia dalam **English** dan **Bahasa Indonesia**. Pertama kali mengikuti bahasa browser;
gunakan tombol **EN / ID** di header untuk berganti (pilihan diingat di browser Anda).
Pesan di konsol mengikuti `-lang`.

## Cara kerja

1. Npcap hanya menangkap paket Photon UDP milik game (read-only; tidak ada yang disuntik atau diotomasi).
2. Order pasar dan history harga di-decode lalu ditulis ke database SQLite lokal.
3. Web UI kecil dari komputer Anda sendiri membaca database itu dan menghitung.

Game hanya mengirim data yang Anda buka, jadi **buka market** di kota yang Anda mau; setiap harga yang
Anda buka tertangkap saat itu juga.

## Unduh (Windows)

1. Pasang [Npcap](https://npcap.com) (wajib, untuk membaca data pasar dari game).
2. Unduh `.zip` terbaru dari [Releases](https://github.com/Tomjerry12345/albion-market-toolkit/releases), lalu ekstrak.
3. Klik dua kali `start.cmd`. Halaman terbuka di http://127.0.0.1:8800.
4. Buka market di game, di kota-kota yang Anda butuhkan.

> Windows mungkin menampilkan peringatan SmartScreen ("Windows protected your PC"). Ini normal untuk
> program tanpa tanda tangan digital: pilih **More info → Run anyway**. Hash SHA256 tersedia di
> halaman Releases untuk memverifikasi file.

## Mulai cepat (Windows)

**Syarat:** [Npcap](https://npcap.com) terpasang (untuk menjalankan). Untuk build: Go 1.26+, compiler C
(`gcc` MSYS2 UCRT64), dan [Npcap SDK](https://npcap.com/#download).

```bat
:: 1. Build (ubah tiga path di atas build.cmd bila lokasi Anda berbeda)
build.cmd

:: 2. Unduh daftar nama item (lihat "Nama item" di bawah)
get-items.cmd

:: 3. Jalankan; halaman terbuka di http://127.0.0.1:8800
albion-market-toolkit.exe
```

Flag berguna: `-addr 127.0.0.1:8801` (port lain), `-data <folder>` (database + `items.txt`),
`-device <teks>` (batasi ke satu adapter), `-list-devices`, `-no-browser`, `-debug`,
`-lang en|id` (bahasa konsol; default mengikuti `LANG`/`LC_ALL`, jika tidak ada maka Inggris).
Hanya alamat loopback yang diterima.

Data tersimpan di `%AppData%\AlbionMarketDataClient\data` (`client.db`, `items.txt`).

## Nama item (`items.txt`)

History harga disimpan dengan **nomor item** dari game, jadi aplikasi butuh tabel
`nomor → nama unik → nama tampilan`. Tabel ini **tidak disertakan** di repo (data game yang dikelola
komunitas); ambil sekali saja:

```bat
get-items.cmd
```

Skrip ini mengunduh [`formatted/items.txt`](https://github.com/ao-data/ao-bin-dumps) dari
**ao-data/ao-bin-dumps** ke folder data (atau beri folder: `get-items.cmd "D:\data-saya"`).
Aplikasi membacanya otomatis, tanpa restart. Tanpa file ini, daftar order tetap jalan tetapi nama item
dan harga dari history tidak tersedia.

- **Format** (satu item per baris): `<nomor>: <NAMA_UNIK> : <Nama tampilan>`, mis. `1056: T5_FIBER : Skyflower`.
- **Perbarui setelah patch game**, karena item baru terus ditambahkan.
- Unduhan hanya dilakukan skrip itu, tidak pernah oleh aplikasi.

## Struktur project

```
main.go              titik masuk, flag, web server lokal
internal/photon      parser protokol Photon (paket → event)
internal/capture     listener Npcap
internal/handlers    ubah event menjadi tulisan ke store
internal/store       penyimpanan SQLite (order, history)
internal/calc        logika untung / rencana / jual stok / stabilitas (murni, ada unit test)
internal/web         API HTTP lokal + UI satu file (index.html)
internal/items       pemuat items.txt
internal/i18n        bahasa pesan konsol (en/id)
```

Test yang tidak butuh capture: `go test ./internal/calc ./internal/store ./internal/book ./internal/i18n`.

**Menambah atau memperbaiki terjemahan:** teks halaman ada di `internal/web/index.html`. Teks sumbernya
bahasa Indonesia; tabel `EN` di bagian atas script memetakan tiap teks Indonesia (spasi dinormalkan)
ke versi Inggrisnya, dan `tx("…")` mencarinya. Tambahkan pasangan ke `EN` untuk menerjemahkan pesan
baru, dengan tetap menjaga placeholder `{0}`, `{1}`. Pesan konsol memakai `i18n.T(id, en)` di Go.

## Kredit & lisensi

Fork dari [albionmarketgg/dataclient](https://github.com/albionmarketgg/dataclient), diubah menjadi
alat yang sepenuhnya lokal. Dibangun dengan [gopacket](https://github.com/gopacket/gopacket),
[Npcap](https://npcap.com), dan [modernc SQLite](https://pkg.go.dev/modernc.org/sqlite).
Nama item dari [ao-data/ao-bin-dumps](https://github.com/ao-data/ao-bin-dumps).

Albion Online adalah merek dagang Sandbox Interactive GmbH. Ini tool buatan penggemar, tidak berafiliasi
dengan Sandbox Interactive. Gunakan dengan risiko sendiri.

Berlisensi **[PolyForm Noncommercial 1.0.0](LICENSE.md)**: bebas dibaca, di-build, dijalankan, dan diubah
untuk keperluan **non-komersial**. Pertahankan `LICENSE.md` beserta baris `Required Notice:` saat
Anda mendistribusikan atau mem-fork.
