# Quest

A solo random **dungeon-crawl RPG** for the command line, rewritten in **Go**.

A conversion of **Percival's Quest** (originally Python by *sirpercival*, 2013;
based here on the Python-3 fork [`peileppe/PercivalsQuest`](https://github.com/peileppe/PercivalsQuest)),
renamed **Quest**. Terminal-first; renderer-agnostic game core so a sprite
frontend (e.g. Ebiten + tiny 32×32 tiles from Dungeon Crawl Stone Soup's
`rltiles`) can be layered on later without changing game logic.

## Build & run

```sh
go build -o quest ./cmd/quest
./quest
```

Or `go run ./cmd/quest`. Requires Go 1.27+. No runtime network or external services.

- Startup **banner** + welcome; enter a player name.
- **Character gen:** race, class, feat(s) (`random` allowed); local name
  generator (no external web service).
- **Town (North Granby):** **Home**, **City-Hall**, **Bazaar**, **Temple**,
  **Dungeon** / `Dungeon N`.
- **Dungeon:** `Explore`, `Leave`, `Backtrack`; random rooms — stairs, chest,
  empty room + sandwich, puzzle, combat.
- **Combat:** `Attack`, class skills, `Run Away`, `Equip`; temp effects.
- **Puzzles:** gold (4-digit Mastermind), riddles, Trial of Being, skip.
- At almost any prompt: `Sheet`, `Equip`, `Help`, `Quit`.
- **Saves:** versioned JSON in `./saves/<player>.json` (atomic); saved on
  Home/Temple; loaded at start. Original used `shelve`/pickle; **not** compatible.

## Layout

```
cmd/quest/            entry point, town/dungeon/deadchar/generate, banner
internal/quest/       renderer-agnostic game core (single package)
internal/data/        embedded JSON (go:embed) — original data files verbatim
internal/data/*.json  pq_*.json content from Percival's Quest
```

### Core files (`internal/quest`)

| file | original |
|---|---|
| `banner.go` | startup `logo`, retitled **Quest** |
| `util.go` | `atk_roll`, `random.choice([randint…x6])`, `collapse_stringlist`, textwrap, ANSI color, `send_to_console` |
| `namegen.go` | `pq_namegen.py`; **`web_namegen` → local namegen** (no dicelog.com XML-RPC) |
| `equipment.go` | `pq_equipment.py` (`pq_item_type/rating/worth`, `pq_treasuregen`, `pq_value`) |
| `character.go` | `PQ_Character` |
| `enemy.go` | `PQ_Enemy`, `PQ_Quest`, `pq_dragonskill` |
| `skills.go` | `pq_skills.py`, `pq_skill_library`, `pq_passive_skills` |
| `combat.go` | `PQ_Combat`, `remove_expired` |
| `puzzle.go` | `PQ_Puzzle` |
| `rpg.go` | `PQ_RPG` (questhall/shop/shrine/explore/…) |
| `io.go` | `choose_from_list`, `get_user_input`, `confirm_quit`, `pq_help`; **readline**: ←/→ edit, ↑/↓ history, TAB completion, persistent `saves/.quest_history` |
| `save.go` | `save`/`load`, `pq_save.listSave/writeSave`; **shelve→JSON** |

## Semantics

Faithful to the original where feasible, including its quirks: 6 stats
(Atk/Def/Ref/Frt/Mnd/Skl); "best-of-6" dice (`random.choice([randint…×6])`);
**integer truncation** (not Python-3 float `/`); `pq_value` rating table;
rating-9→clamp; ring value 3000; `lvl≥10` dragons + `pq_dragonskill`; backtrack
formula; shrine sliding-tithe math; Mastermind scoring (`rectus/proxime/malum`);
`textwrap.fill`-style wrapping; ANSI bold/color.

**Deliberate fixes for original latent bugs** (see `FIXES.md`): e.g.
`'improvedinitiative' in …` substring; `ImprovedInititiative` misspelling;
`pq_missile` float `range`; `(progress+1)/2` float index; `string.letters`;
`self.char.player`; `hasattr(user,'player')`; `pq_smite` aliasing mutation;
`pq_fear` `" Defense"`; the peileppe `dict_return` type-key gear/store bug; the
`web_namegen→dicelog.com` network call (and Py2 `xmlrpclib`); `pq_save.writeSave
db[oldName]`; **7-element `stat` arrays** tolerated (first 6 used); `shelve`→JSON;
**no `*RPG` cycle** in saves.

## Original feature notes

Original has **no tilemap and no sprites**; it's pure ANSI text. **No sprite
art ships in PercivalsQuest** (`images/blank.gif` unused; `pq_art_strings.json`
orphaned in upstream). Sprites are an additive layer. Suggested "little sprite"
source: **Dungeon Crawl Stone Soup `crawl-ref/source/rltiles`** — 32×32
transparent PNGs, **CC0-majority + public-domain RLTiles**, ship its
`license.txt` + attribution (`CREDITS.txt`, https://github.com/crawl/tiles).
Recommended engine for a graphical frontend: **Ebitengine (`ebiten/v2`)**.

## Credits & license

- Original **Percival's Quest** by **sirpercival** (2013), unlicensed upstream;
  Python-3 base **peileppe/PercivalsQuest**; this Go rewrite named **Quest**.
- Original `colorama` (BSD-3) was vendored; **not needed in Go** (ANSI directly).
- Game **data** (`internal/data/*.json`) comes from Percival's Quest.
- This Go code: see `LICENSE` (MIT). **No sprite/tile assets are included.**

See `FIXES.md` for exactly what changed vs. the Python originals.
