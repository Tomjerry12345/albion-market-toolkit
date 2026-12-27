# Albion Market Toolkit

> English · [Bahasa Indonesia](README.id.md)

A **local-first** toolkit for **[Albion Online](https://albiononline.com)** traders. It passively reads
the market data your own game client already receives, stores it in a SQLite file on your PC, and gives
you tools to decide what to gather, refine, buy and sell. **No account, no server, no uploads** — the
app makes no network connections and its web page is bound to `127.0.0.1` only.

## Features

| Tab                   | What it does                                                                                                                                                                                                                                                                                                                                                    |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Order list**        | Current buy/sell orders per city, captured as you browse the in-game market.                                                                                                                                                                                                                                                                                    |
| **Profit calculator** | Gathering and refining profit per tier, with order- or history-based prices.                                                                                                                                                                                                                                                                                    |
| **Shopping plan**     | How much to buy, where to buy it, and where to sell the refined result (sold per day, profit, margin). When a plan is incomplete or not worth finishing, it also shows the best city to sell the raw stock you already hold.                                                                                                                                    |
| **Trip load**         | What earns the most silver in **one trip** with a limited carrying capacity. Items weigh differently, so cargo is ranked by profit per kg; shows each cargo on its own best route plus a mixed load for the best route (limited by weight, stock, sell-city demand, days of sales and your capital). Covers selling raw, selling refined, and refine-then-sell. Also: sell price from the history average, a share of the safe daily volume (25th percentile over 7 days) and a **Sell certainty** badge (Safe / Caution / Risky). |
| **Margin stability**  | How steady a margin has been over recent days.                                                                                                                                                                                                                                                                                                                  |
| **History check**     | Which items have price history, and which are missing from `items.txt`.                                                                                                                                                                                                                                                                                         |

## Language

The web page is available in **English** and **Bahasa Indonesia**. It follows your browser language the
first time; use the **EN / ID** button in the header to switch (the choice is remembered in your browser).
Console messages follow `-lang`.

## How it works

1. Npcap captures only the game's Photon UDP packets (read-only; nothing is injected or automated).
2. Market orders and price history are decoded and written to a local SQLite database.
3. A small web UI served from your own machine reads that database and does the calculations.

Because the game only sends the data you actually open, **browse the market** in the cities you care
about; every price you open is captured in real time.

## Download (Windows)

1. Install [Npcap](https://npcap.com) (required to capture market data from the game).
2. Download the latest `.zip` from [Releases](https://github.com/Tomjerry12345/albion-market-toolkit/releases) and extract it.
3. Double-click `start.cmd`. The page opens at http://127.0.0.1:8800.
4. Open the market in-game in the cities you care about.

> Windows may show a SmartScreen warning ("Windows protected your PC"). This is normal for
> unsigned programs: choose **More info → Run anyway**. A SHA256 hash is published on the
> Releases page so you can verify the file.

## Quick start (Windows)

**Requirements:** [Npcap](https://npcap.com) installed (to run). To build: Go 1.26+, a C compiler
(MSYS2 UCRT64 `gcc`), and the [Npcap SDK](https://npcap.com/#download).

```bat
:: 1. Build (edit the three paths at the top of build.cmd if yours differ)
build.cmd

:: 2. Download the item-name table (see "Item names" below)
get-items.cmd

:: 3. Run; the page opens at http://127.0.0.1:8800
albion-market-toolkit.exe
```

Useful flags: `-addr 127.0.0.1:8801` (another port), `-data <folder>` (database + `items.txt`),
`-device <text>` (limit capture to one network adapter), `-list-devices`, `-no-browser`, `-debug`,
`-lang en|id` (console language; default follows `LANG`/`LC_ALL`, otherwise English).
Only loopback addresses are accepted.

Data lives in `%AppData%\AlbionMarketDataClient\data` (`client.db`, `items.txt`).

## Item names (`items.txt`)

Price history is stored by the game's **numeric item id**, so the app needs a table that maps
`id → unique name → display name`. That table is **not bundled** in this repository (it is game data
maintained by the community); fetch it once:

```bat
get-items.cmd
```

This downloads [`formatted/items.txt`](https://github.com/ao-data/ao-bin-dumps) from
**ao-data/ao-bin-dumps** into the data folder (or pass a folder: `get-items.cmd "D:\my\data"`).
The app loads it automatically — no restart needed. Without it, the order list still works but
names and history-based prices do not.

- **Format** (one item per line): `<id>: <UNIQUE_NAME> : <Display name>`, e.g. `1056: T5_FIBER : Skyflower`.
- **Update it after game patches**, since new items are added over time.
- The download is done by that script only, never by the app itself.

## Project layout

```
main.go              entry point, flags, local web server
internal/photon      Photon protocol parser (packets → events)
internal/capture     Npcap listener
internal/handlers    turns decoded events into store writes
internal/store       SQLite storage (orders, history)
internal/calc        profit / plan / stock-sale / stability logic (pure, unit-tested)
internal/web         local HTTP API + single-file UI (index.html)
internal/items       items.txt loader
internal/i18n        console-message language (en/id)
```

Run the tests that need no capture hardware with `go test ./internal/calc ./internal/store ./internal/book ./internal/i18n`.

**Adding or fixing a translation:** page text lives in `internal/web/index.html`. The source text is
Indonesian; the `EN` table near the top of the script maps each (whitespace-normalised) Indonesian
string to its English version, and `tx("…")` looks it up. Add the pair to `EN` to translate a new
message, keeping any `{0}`, `{1}` placeholders. Console messages use `i18n.T(id, en)` in Go.

## Credits & license

Forked from [albionmarketgg/dataclient](https://github.com/albionmarketgg/dataclient) and reworked into
a fully local tool. Built with [gopacket](https://github.com/gopacket/gopacket),
[Npcap](https://npcap.com) and [modernc SQLite](https://pkg.go.dev/modernc.org/sqlite).
Item names come from [ao-data/ao-bin-dumps](https://github.com/ao-data/ao-bin-dumps).

Albion Online is a trademark of Sandbox Interactive GmbH. This is a fan-made tool and is not affiliated
with or endorsed by Sandbox Interactive. Use at your own risk.

Licensed under the **[PolyForm Noncommercial License 1.0.0](LICENSE.md)**: free to read, build, run and
modify for **non-commercial** use. Keep `LICENSE.md` and its `Required Notice:` line when you
redistribute or fork.
