package quest

import (
	"strconv"
	"strings"
)

// ---- enemies (pq_enemies.py) ----

type Enemy struct {
	Name         string      `json:"name"`
	Level        [2]int      `json:"level"`
	Hitpoints    [2]int      `json:"hitpoints"`
	Skillpoints  [2]int      `json:"skillpoints"`
	Stats        [6]int      `json:"stats"`
	Treasure     LootBag     `json:"treasure"`
	Skill        string      `json:"skill"`
	Temp         Temp        `json:"temp"`
	Combat       CombatBlock `json:"combat"`
	Skillcounter int         `json:"skillcounter"`
	Flee         bool        `json:"flee"`
}

// Quest is a quest monster (PQ_Quest).
type Quest struct {
	Enemy
	Description string   `json:"description"`
	Artifact    []string `json:"artifact"`
}

func NewEnemy() *Enemy {
	return &Enemy{
		Level:        [2]int{0, 0},
		Hitpoints:    [2]int{0, 0},
		Skillpoints:  [2]int{0, 0},
		Treasure:     LootBag{"weapon": "", "armor": "", "ring": "", "gp": 0},
		Temp:         NewTemp(),
		Combat:       CombatBlock{Atk: [2]int{0, 0}, Dfn: [2]int{0, 0}},
		Skillcounter: 1,
		Flee:         true,
	}
}

// ---- Combatant impl (Enemy) ----

func (e *Enemy) IsPlayer() bool      { return false }
func (e *Enemy) DisplayName() string { return e.Name }
func (e *Enemy) PlayerName() string  { return "" }
func (e *Enemy) Ouch(d int)          { e.Hitpoints[0] -= d }
func (e *Enemy) Huh(d int)           { e.Skillpoints[0] -= d }
func (e *Enemy) Cure(h int) {
	if e.Hitpoints[0]+h > e.Hitpoints[1] {
		e.Hitpoints[0] = e.Hitpoints[1]
	} else {
		e.Hitpoints[0] += h
	}
}
func (e *Enemy) HP() (int, int)  { return e.Hitpoints[0], e.Hitpoints[1] }
func (e *Enemy) SP() (int, int)  { return e.Skillpoints[0], e.Skillpoints[1] }
func (e *Enemy) Stat(i int) int  { return e.Stats[i] }
func (e *Enemy) StatArr() [6]int { return e.Stats }
func (e *Enemy) LevelNum() int   { return e.Level[1] }
func (e *Enemy) SkillList() []string {
	if e.Skill == "" {
		return nil
	}
	return []string{e.Skill}
}
func (e *Enemy) HasSkill(s string) bool    { return e.Skill == s }
func (e *Enemy) CombatStats() *CombatBlock { return &e.Combat }
func (e *Enemy) TempPtr() *Temp            { return &e.Temp }
func (e *Enemy) TempBonus(stats []string, bonus, turns int) {
	tempBonus(e.TempPtr(), stats, bonus, turns)
}

func (e *Enemy) ResetSkillcounter() { e.Skillcounter = 1 }

func rollHP(stats3, lvl int) int {
	lo := stats3 / 2
	if lo < 1 {
		lo = 1
	}
	return Choice6(lo, stats3)
}

// Gen generates a monster based on dungeon level.
func (e *Enemy) Gen(lev int) {
	var lvl int
	if lev < 2 {
		lvl = Choice6Pick([]int{lev, lev, lev, lev, lev + 1})
	} else {
		lvl = Choice6Pick([]int{lev - 1, lev, lev, lev, lev + 1})
	}
	if lvl >= 10 { // level 10+: dragons!
		e.Dragongen(lvl)
		return
	}
	levelKey := strconv.Itoa(lvl)
	monsters, ok := D.Bestiary[levelKey]
	if !ok || len(monsters) == 0 {
		// fall back to nearest available level
		monsters = D.Bestiary["9"]
	}
	names := make([]string, 0, len(monsters))
	for k := range monsters {
		names = append(names, k)
	}
	e.Level = [2]int{lvl, lvl}
	e.Name = Choice(names)
	thisMonster := monsters[e.Name]
	base := trimmedStat(thisMonster.Stat)
	for i := 0; i < 6; i++ {
		e.Stats[i] = Choice6(1, 6) + base[i]
	}
	e.Skill = thisMonster.Skill
	hp := [2]int{0, 0}
	for i := 0; i < lvl; i++ {
		hpi := rollHP(e.Stats[3], lvl)
		hp[0] += hpi
		hp[1] += hpi
	}
	e.Hitpoints = hp
	spiLo := e.Stats[5]
	if spiLo < 1 {
		spiLo = 1
	}
	spi := Choice6(1, spiLo) + 2*(lvl-1)
	e.Skillpoints = [2]int{spi, spi}
	e.Treasure = treasureToLoot(PQTreasuregen(lvl))
	e.Combat.Atk = [2]int{0, e.Stats[0]}
	e.Combat.Dfn = [2]int{0, e.Stats[1]}
	if thisMonster.Flee != nil {
		e.Flee = *thisMonster.Flee
	} else {
		e.Flee = true
	}
}

func Choice6Pick(list []int) int { return Choice(list) }

func treasureToLoot(t Treasure) LootBag {
	b := LootBag{"weapon": t.Weapon, "armor": t.Armor, "ring": t.Ring, "gp": t.GP}
	return b
}

// Dragongen generates a random dragon for level 10+.
func (e *Enemy) Dragongen(lvl int) {
	e.Level = [2]int{lvl, lvl}
	dragonColors := sortedStrKeys(PQDragonSkill)
	color := choiceStr6(dragonColors)
	if s, ok := DragonNamegen(2, 6, 1).(string); ok {
		e.Name = s + " the " + color + " Dragon"
	} else {
		e.Name = "Dragon the " + color + " Dragon"
	}
	for i := 0; i < 6; i++ {
		e.Stats[i] = Choice6(1, 6) + lvl - 5
	}
	e.Skill = PQDragonSkill[color]
	hp := [2]int{0, 0}
	for i := 0; i < lvl; i++ {
		hpi := rollHP(e.Stats[3], lvl)
		hp[0] += hpi
		hp[1] += hpi
	}
	e.Hitpoints = hp
	spiLo := e.Stats[5]
	if spiLo < 1 {
		spiLo = 1
	}
	spi := Choice6(1, spiLo) + 2*(lvl-1)
	e.Skillpoints = [2]int{spi, spi}
	e.Treasure = treasureToLoot(PQTreasuregen(lvl))
	e.Combat.Atk = [2]int{lvl / 3, e.Stats[0]}
	e.Combat.Dfn = [2]int{lvl / 3, e.Stats[1]}
	e.Flee = false
}

func sortedStrKeys(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sortStrings(ks)
	return ks
}

func sortStrings(s []string) { sortStr(s) }

func sortStr(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

// NewQuest creates a quest monster.
func NewQuest() *Quest {
	return &Quest{Enemy: *NewEnemy()}
}

// Gen quest monster + artifact.
func (q *Quest) GenQuest(lvl int) {
	q.Level = [2]int{lvl, lvl}
	if s, ok := SimpleNamegen(2, 5, 1).(string); ok {
		q.Name = Capitalize(s)
	}
	q.Description = ""
	if s, ok := MonsterGen(1).(string); ok {
		q.Description = s
	}
	for i := 0; i < 6; i++ {
		q.Stats[i] = Choice6(1, 6) + lvl
	}
	var artifact string
	if s, ok := Artygen(1).(string); ok {
		artifact = s
	}
	parts := strings.SplitN(artifact, ":", 2)
	q.Treasure["quest"] = strings.TrimSpace(parts[0])
	q.Artifact = make([]string, len(parts))
	for i, p := range parts {
		q.Artifact[i] = strings.TrimSpace(p)
	}
	q.Skill = "Cure"
	hp := [2]int{0, 0}
	for i := 0; i < lvl; i++ {
		hpi := rollHP(q.Stats[3], lvl)
		hp[0] += hpi
		hp[1] += hpi
	}
	q.Hitpoints = hp
	spiLo := q.Stats[5]
	if spiLo < 1 {
		spiLo = 1
	}
	spi := Choice6(1, spiLo) + 2*(lvl-1)
	q.Skillpoints = [2]int{spi, spi}
	q.Combat.Atk = [2]int{lvl / 2, q.Stats[0]}
	q.Combat.Dfn = [2]int{lvl / 2, q.Stats[1]}
	q.Flee = false
}
