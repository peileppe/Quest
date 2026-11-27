# Conversion notes & deliberate fixes

Base: `sirpercival/PercivalsQuest` (Python 2, 2013) + `peileppe/PercivalsQuest`
(Python-3 fork, last 2020-09-16). Goal was a faithful Go reimplementation named
**Quest**, not bug-for-bug parity. Original is **nondeterministic**, can't run
here (Python 2 removed; Python 3 hits `SyntaxError`/`TypeError`), and depends on
an external service — parity is *semantic*, verified by reading source + unit
tests, **not** golden-output diffing.

## Python-2 → Go semantics reproduced

- `random.randint(a,b)` **inclusive**; `random.random()`; `random.choice`;
  `random.sample`; and crucially **`random.choice([randint(a,b) for _ in range(6)])`
  "best-of-6"** everywhere (`Choice6`, `Choice6Fn`, `choiceStr6`, `choiceSample6`).
- **Integer truncation** on `/` (`/2`,`/3`,`/10`,`(progress+1)/2`,`hit/2`,`lvl/2`,
  `knowledge`,`num_missile`,`max_rating`,`max_magic`,`nonmagic`,…).
- `dict.keys()` lists → Go `range`; **Go map order randomized**, so original
  nondeterministic key ordering isn't relied on; loot output sorted for stability.
- `.get(k,0)`/`.get(...,'')` → `v, ok`; `None`→nil/`""`; `hasattr(x,'gear')`
  → `Combatant.IsPlayer()`.
- `textwrap.fill` (~70 col) → `WordWrap`; `string.capitalize`→`Capitalize`;
  `string.letters`→ASCII letters; `''.join`; `' '.join`.
- `send_to_console(*a)` joins with `''`; `time.sleep(0.5)` (original Py2 pacing;
  **disabled in peileppe**; not applied); `colorama`→raw ANSI; `raw_input`→`bufio`.
- `string`/`int` conversions; `int(...)` (peileppe) not needed.
- `PQ_Character.temp` `{stats,statturns,condition}`; `remove_expired`
  **decrement-then-delete**; `temp_bonus` magnitude rule.
- `pq_item_type`→`(kind,subtype,ok)`; ring case-insensitive; rating case-sensitive;
  `pq_value` 0..8; **rating clamped**; ring=3000; unknown=0.
- `atk_roll` exact (`hi<=lo` flat; 6-rolls pick; adjustments; `atk-dfn`).
- Combat `turn=-1`, `turnorder`, `turn%2`, `done`, initiative tie-breaks; `remove_expired`.
- `PQ_Enemy` `hitpoints` accumulation over `range(lvl)`; `spi`; `flee`;
  `pq_dragonskill`; dragon `lvl/3`,`lvl/2`; `PQ_Quest`; bestiary `flee`.
- `pq_skill_library` (22) + `pq_passive_skills` (12); `Flee` special; skill results.
- Town wording **peileppe renames**: City-Hall / Bazaar / Temple; `North Granby`.
- **`pq_treasuregen`, `pq_treasuregen` keys `armor/weapon/ring/gp`.**

## Python-3-migration leftovers in peileppe that we do NOT inherit

- `string.letters` (pq_puzzle) → ASCII.
- `random.choice(dict.keys())` (dragon `pq_dragonskill`, `new_char`, `pq_bushido`,
  `choose_from_list rand` + `random.choice(dict_keys)`) → sorted/shuffled slices.
- **Py3 `/`→float** leakage (`num_missile`,`progress`,`hit/2`,`knowledge`,…) → int.
- `pq_puzzle.py` left Python-2-identical in fork → ported properly.
- `pq_save.writeSave` `db[oldName]` → uses actual key.
- `pq_cure` `hasattr(user,'player')`/`(len(user.name)>1)` → `IsPlayer()`.

## Deliberate fixes for original latent bugs

- `feat.lower() in 'improvedinitiative'` **substring** → `== "improvedinitiative"`.
- **`ImprovedInititiative`** (misspelled feat check) → `ImprovedInitiative`.
- `pq_missile` `num_missile` float `range` → int; `"Reflex"`→`"Reflexes"`? *kept* `"Reflex"` (original reads "Reflex"; nothing sets it — faithful, harmless). 
- `(progress+1)/2` float `progmsg[float]` → int.
- `string.letters`→ascii; `self.char.player`→`PlayerName()`; `hasattr(user,'player')`.
- `pq_petrify` returns **remaining hp** (faithful); `pq_dominate`/`pq_telekinesis` hit **target** (faithful).
- `pq_smite` **aliasing mutation** of `combat['atk']` → local copy (Go value semantics).
- `pq_fear` `" Defense"` (leading space) → `"Defense"`.
- `pq_acidspray` `debuff` **positive** (original adds +; docstring says debuff) — **kept faithful**.
- `pq_trip` `debuff` **positive** to target `Attack` — **kept faithful**.
- Trial-of-Being `self.damage=result` (negative) + `damage>0` check → **no hp applied (faithful)**.
- `pq_bardicknowledge` missing `pq_stats_short` → `PQStatsShort`.
- `pq_spellcraft`/`pq_stealth` `pass`, unused `pq_passive_skills` → kept (no-op + exposed).
- `collapse_stringlist` `if type(i) is list: i=i[0]` — N/A in Go (strings only).
- `PQ_Character.temp_bonus` checks `self.temp.get(i)` vs enemy `temp['stats'].get(i)` → `Stats`.
- **`web_namegen` → dicelog.com XML-RPC removed**; local `SimpleNamegen` (Py2 `xmlrpclib`
  can't follow 301; service now POST→405; Go has no stdlib XML-RPC). peileppe stubbed
  `'the young'`; we generate a real local name.
- **`shelve`/pickle → versioned JSON**; **`PQ_Character.rpg` back-reference `json:"-"`**
  (original pickled a **cycle**); transient combat/puzzle not saved; atomic write;
  `~/.pq_saves`/`saves/pq_saves`→`./saves/<player>.json`.
- **`dict_return`** (peileppe) returned a **type key** as gear name + shuffled key,
  not `pq_gear[...][key]['0']`; `__init__`/`chargen`/`new_char` store bugs → original correct behavior.
- **`pq_gear` 7-element `stat` arrays** in expanded bestiary → first 6 used (Go `[6]int`
  would silently discard; we read `[]int` + trim).
- **`readline` tab-completion** not ported (no stdlib; optional external lib); EOF→exit;
  `quit()`→`os.Exit(0)`.
- `pq_log` (`logging`→`console-pq.log`) not ported. `confirm_quit` message updated
  (original says "DO YA, PUNK???" in Py2 upstream; fork trimmed).
- `pq_art_strings.json`/`images/blank.gif` (unused upstream) not carried over.
- **Sprites**: original has none; additive layer (Ebiten + DCSS rltiles) — not in this CLI build.

## Name / text spacing fixes

- **Mayor Percival in City-Hall addresses your *player* name** (`name[1]`, e.g.
  `vernon`) for `'X! Just the person…'` and `'You're a True Hero, X!'`.
  Original addresses `name[0]`, a **separate randomly generated character name**
  (`web_namegen`; peileppe stubbed `the young`); my local namegen would
  otherwise show an unrelated random name, which read as a "name bug". Your
  **player name** (`name[1]`) is what you enter at `Please enter your player
  name>`; the **generated character name** (`name[0]`) still shows on the sheet
  as `name[0] (Player: name[1])`. (Death message uses `name[1]`, as original.)
- `MonsterGen` prey list spacing → `"X, Y and Z"`; `…Description + " This
  monstrosity…"` (original had `magical beastsand` / `dawn.This`).

## Known remaining quirks (faithful, not fixed)

- `pq_acidspray`,`pq_trip` apply **positive** debuffs (original).
- `pq_missile` reads `temp["Reflex"]` (never set) (original).
- `pq_petrify` damage = user's current hp (original).
- `pq_passive_skills` defined but not wired into combat (original).
- `PQ_RPG.Transactions` buy removes `count` copies w/o checking stock (original);
  recursion; string `count`.
- `PQ_Puzzle` riddle `strings.EqualFold` vs original `upper()==answer` (answers UPPERCASE keys).
- `Sandgen` grammar (`a modest`), `MonsterGen` `filterOut` approximates original `x not in pr`,
  `strings.HasPrefix(atk,"and")`, no-op removed. `simple_namegen` `selection` total not mutated.
- `PQ_Quest` `artifact` split on first `:`; `capitalize`.
- Names: original Py2 `capitalize`; `web_namegen`→local (name no longer `the young` stub).
