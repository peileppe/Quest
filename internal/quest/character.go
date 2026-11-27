package quest

import (
	"sort"
	"strconv"
	"strings"
)

// ---- character (pq_characters.py) ----

type GearSlot struct {
	Name   string `json:"name"`
	Rating int    `json:"rating"`
}

type Gear struct {
	Armor  GearSlot `json:"armor"`
	Weapon GearSlot `json:"weapon"`
	Ring   string   `json:"ring"`
}

type Loot struct {
	Quest string   `json:"quest"`
	GP    int      `json:"gp"`
	Items []string `json:"items"`
}

// LootBag is the untyped loot map used by DefeatEnemy (keys: gp,quest,armor,weapon,ring).
type LootBag map[string]any

// Character is the player character (PQ_Character).
type Character struct {
	Name        [2]string   `json:"name"`  // character, player
	Level       [2]int      `json:"level"` // exp, level
	Hitpoints   [2]int      `json:"hitpoints"`
	Skillpoints [2]int      `json:"skillpoints"`
	RaceClass   [2]string   `json:"raceclass"`
	Skill       []string    `json:"skill"`
	Stats       [6]int      `json:"stats"`
	Feats       []string    `json:"feats"`
	Combat      CombatBlock `json:"combat"`
	Gear        Gear        `json:"gear"`
	Loot        Loot        `json:"loot"`
	Temp        Temp        `json:"temp"`
	Dead        bool        `json:"dead"`
	QuestStatus string      `json:"queststatus"`

	RPG *RPG `json:"-"`
}

func NewCharacter(r *RPG) *Character {
	return &Character{
		Name:        [2]string{"", ""},
		Level:       [2]int{0, 1},
		Hitpoints:   [2]int{1, 1},
		Skillpoints: [2]int{1, 1},
		Combat:      CombatBlock{Atk: [2]int{0, 0}, Dfn: [2]int{0, 0}},
		Gear:        Gear{Armor: GearSlot{}, Weapon: GearSlot{}, Ring: ""},
		Loot:        Loot{Quest: "", GP: 0, Items: []string{}},
		Temp:        NewTemp(),
		QuestStatus: "inactive",
		RPG:         r,
	}
}

// ---- Combatant impl ----

func (c *Character) IsPlayer() bool      { return true }
func (c *Character) DisplayName() string { return c.Name[0] }
func (c *Character) PlayerName() string  { return c.Name[1] }
func (c *Character) Ouch(d int)          { c.Hitpoints[0] -= d }
func (c *Character) Huh(d int)           { c.Skillpoints[0] -= d }
func (c *Character) Cure(h int) {
	if c.Hitpoints[0]+h > c.Hitpoints[1] {
		c.Hitpoints[0] = c.Hitpoints[1]
	} else {
		c.Hitpoints[0] += h
	}
}
func (c *Character) HP() (int, int)      { return c.Hitpoints[0], c.Hitpoints[1] }
func (c *Character) SP() (int, int)      { return c.Skillpoints[0], c.Skillpoints[1] }
func (c *Character) Stat(i int) int      { return c.Stats[i] }
func (c *Character) StatArr() [6]int     { return c.Stats }
func (c *Character) LevelNum() int       { return c.Level[1] }
func (c *Character) SkillList() []string { return c.Skill }
func (c *Character) HasSkill(s string) bool {
	for _, k := range c.Skill {
		if k == s {
			return true
		}
	}
	return false
}
func (c *Character) CombatStats() *CombatBlock { return &c.Combat }
func (c *Character) TempPtr() *Temp            { return &c.Temp }
func (c *Character) TempBonus(stats []string, bonus, turns int) {
	tempBonus(c.TempPtr(), stats, bonus, turns)
}

// Chargen interactive character generation.
func (c *Character) Chargen(player string) {
	SendToConsole(WordWrap("It's time to generate a character! At any of the prompts below, enter 'random' (no quotes) to use a random choice.", 70) + "\n")
	races := sortedKeys(D.Races)
	SendToConsole("Available races: " + strings.Join(races, ", ") + "\n")
	race := ChooseFromList("Race> ", races, true, c, []string{"sheet", "help"})
	classes := sortedKeys(D.Classes)
	SendToConsole("Available classes: " + strings.Join(classes, ", ") + "\n")
	clas := ChooseFromList("Class> ", classes, true, c, []string{"sheet", "help"})
	nfeat := 1
	if strings.EqualFold(race, "human") {
		nfeat = 2
	}
	featNames := sortedFeats()
	SendToConsole("Available feats: " + strings.Join(featNames, ", ") + "\n")
	var feats []string
	for i := 0; i < nfeat; i++ {
		feat := ChooseFromList("Feat> ", featNames, true, c, []string{"sheet", "help"})
		feats = append(feats, feat)
	}
	c.Chargenerate(race, clas, feats, player)
	c.TellChar()
}

// Chargenerate fills a character. Local namegen (original used web_namegen; fork stubbed 'the young').
func (c *Character) Chargenerate(race, clas string, feats []string, player string) {
	// Your *name* is what you entered; no separate random "character name".
	// (Original generated name[0] via web_namegen + kept player name[1];
	// peileppe stubbed name[0]='the young'. That produced confusing extra names.)
	c.Name = [2]string{player, player}
	c.Level = [2]int{0, 1}
	c.RaceClass = [2]string{race, clas}
	c.Loot.GP = 0
	classStat := trimmedStat(D.Classes[clas].Stat)
	raceStat := trimmedStat(D.Races[race].Stat)
	for i := 0; i < 6; i++ {
		c.Stats[i] = Choice6(1, 4) + classStat[i] + raceStat[i]
	}
	c.Feats = append([]string{}, feats...)
	for _, f := range feats {
		fl := strings.ToLower(f)
		if fl == "improvedinitiative" { // fixed original `feat.lower() in 'improvedinitiative'` substring bug
			c.Combat.Initiative += 2
			continue
		}
		for j, idx := range PQFeats {
			if strings.ToLower(j) == fl {
				if idx >= 0 {
					c.Stats[idx] += 2
				}
				break
			}
		}
	}
	c.Hitpoints = [2]int{c.Stats[3], c.Stats[3]}
	c.Skillpoints = [2]int{c.Stats[5], c.Stats[5]}
	c.Gear.Armor.Name = D.Gear.RArmor[Choice(randKeysStr(D.Gear.RArmor))]["0"]
	c.Gear.Armor.Rating = 0
	c.Gear.Weapon.Name = D.Gear.RWeapon[Choice(randKeysStr(D.Gear.RWeapon))]["0"]
	c.Gear.Weapon.Rating = 0
	c.Gear.Ring = ""
	c.Combat.Atk = [2]int{c.Gear.Weapon.Rating, c.Stats[0]}
	c.Combat.Dfn = [2]int{c.Gear.Armor.Rating, c.Stats[1]}
	c.Skill = []string{D.Classes[c.RaceClass[1]].Skill}
}

// TellChar prints the character sheet.
func (c *Character) TellChar() {
	for _, line := range c.SheetString() {
		SendToConsole(line + "\n")
	}
	SendToConsole("\n")
}

// SheetString returns the character sheet lines.
func (c *Character) SheetString() []string {
	bold, end := Ansi.Bold(), Ansi.End()
	var lines []string
	lines = append(lines, bold+Ansi.Green()+c.Name[0]+end+" (Player: "+c.Name[1]+")")
	lines = append(lines, bold+strings.Join([]string{Capitalize(c.RaceClass[0]), Capitalize(c.RaceClass[1]), strconv.Itoa(c.Level[1])}, " ")+end)

	var statParts []string
	for i := 0; i < 6; i++ {
		statParts = append(statParts, bold+PQStatsShort[i]+end, strconv.Itoa(c.Stats[i]))
	}
	stats := strings.Join(statParts, " ")
	feats := strings.Join(CollapseStringList(c.Feats, true, true), ", ")
	head := strings.Join([]string{
		stats,
		bold + "hp " + end + strconv.Itoa(c.Hitpoints[0]) + "/" + strconv.Itoa(c.Hitpoints[1]),
		bold + "sp " + end + strconv.Itoa(c.Skillpoints[0]) + "/" + strconv.Itoa(c.Skillpoints[1]),
		bold + "exp " + end + strconv.Itoa(c.Level[0]) + "/" + strconv.Itoa(c.Level[1]*10),
	}, "; ")
	lines = append(lines, head)
	lines = append(lines, WordWrap(feats, 70))

	var armor, weapon, ring string
	if c.Gear.Armor.Name == "" {
		armor = bold + "Armor:" + end + " None (0)"
	} else {
		armor = bold + "Armor:" + end + " " + c.Gear.Armor.Name + " (" + strconv.Itoa(c.Gear.Armor.Rating) + ")"
	}
	if c.Gear.Weapon.Name == "" {
		weapon = bold + "Weapon:" + end + " None (-1)"
	} else {
		weapon = bold + "Weapon:" + end + " " + c.Gear.Weapon.Name + " (" + strconv.Itoa(c.Gear.Weapon.Rating) + ")"
	}
	if c.Gear.Ring == "" {
		ring = bold + "Ring:" + end + " None"
	} else {
		ring = bold + "Ring:" + end + " " + c.Gear.Ring
	}
	lines = append(lines, strings.Join([]string{bold + "Skills: " + end + strings.Join(c.Skill, ", "), armor, weapon, ring}, "; "))

	lootbag := CollapseStringList(c.Loot.Items, true, true)
	ringNames := ringKeys()
	for i, f := range lootbag {
		for _, l := range strings.Fields(f) {
			for _, rk := range ringNames {
				if strings.EqualFold(l, rk) {
					lootbag[i] = "Ring of " + lootbag[i]
					break
				}
			}
		}
	}
	lootStr := "None"
	if len(lootbag) > 0 {
		lootStr = strings.Join(lootbag, ", ")
	}
	lines = append(lines, WordWrap(strconv.Itoa(c.Loot.GP)+" gp; loot: "+lootStr, 70))
	return lines
}

func ringKeys() []string {
	ks := make([]string, 0, len(D.Magic.Ring))
	for k := range D.Magic.Ring {
		ks = append(ks, k)
	}
	return ks
}

func sortedKeys[T any](m map[string]T) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func sortedFeats() []string {
	ks := make([]string, 0, len(PQFeats))
	for k := range PQFeats {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// LevelUp increases level, choosing a feat.
func (c *Character) LevelUp() {
	c.Level[0] -= c.Level[1] * 10
	c.Level[1]++
	SendToConsole("You have leveled up! Please choose a feat; if you would like one randomly chosen for you, enter Random.\n")
	featNames := sortedFeats()
	SendToConsole("Available feats: " + strings.Join(featNames, ", ") + "\n")
	featChoice := ChooseFromList("Feat> ", featNames, true, c, []string{"sheet", "help", "equip"})
	fl := strings.ToLower(featChoice)
	if fl == "improvedinitiative" { // fixed original `feat_choice.lower() in 'improvedinitiative'`
		c.Combat.Initiative += 2
		c.Feats = append(c.Feats, "ImprovedInitiative")
	} else {
		for _, i := range featNames {
			if strings.ToLower(i) == fl {
				if idx, ok := PQFeats[i]; ok && idx >= 0 {
					c.Stats[idx] += 2
				}
				c.Feats = append(c.Feats, i)
				break
			}
		}
	}
	c.Hitpoints[1] += Choice6(maxInt(1, c.Stats[3]/2), 1+c.Stats[3])
	c.Skillpoints[1] += 2
	c.Combat.Atk = [2]int{c.Gear.Weapon.Rating, c.Stats[0]}
	c.Combat.Dfn = [2]int{c.Gear.Armor.Rating, c.Stats[1]}
	if c.RPG != nil {
		c.RPG.AddShopItem()
	}
	SendToConsole("Level up complete!\n")
	c.TellChar()
}

// Sleep restores hp/sp and clears temp.
func (c *Character) Sleep() {
	c.Temp.Reset()
	c.Hitpoints[0] = c.Hitpoints[1]
	c.Skillpoints[0] = c.Skillpoints[1]
}

// Sammich eats a sandwich in an empty room.
func (c *Character) Sammich(level int) {
	c.Temp.Reset()
	c.Cure(level)
	if c.Skillpoints[0]+level > c.Skillpoints[1] {
		c.Skillpoints[0] = c.Skillpoints[1]
	} else {
		c.Skillpoints[0] += level
	}
}

// Equip picks an item from the lootbag.
func (c *Character) Equip() {
	if len(c.Loot.Items) == 0 {
		SendToConsole("You have nothing to equip!\n")
		return
	}
	SendToConsole("What would you like to equip?\n")
	var lootbag []string
	for _, i := range c.Loot.Items {
		isRing := false
		for rk := range D.Magic.Ring {
			if i == rk {
				isRing = true
				break
			}
		}
		if isRing {
			lootbag = append(lootbag, "Ring of "+i)
		} else {
			lootbag = append(lootbag, i)
		}
	}
	basic := CollapseStringList(lootbag, true, false)
	SendToConsole(WordWrap("Lootbag: "+strings.Join(CollapseStringList(lootbag, true, true), ", "), 70) + "\n")
	equipment := ChooseFromList("Equip> ", basic, false, c, []string{"sheet", "help"})
	oldequip := c.Changequip(equipment)
	SendToConsole(equipment + " equipped!\n")
	if oldequip != "" {
		SendToConsole(oldequip + " unequipped!\n")
	}
}

// Changequip equips an item, returning previously equipped item.
func (c *Character) Changequip(equipment string) string {
	equipment = strings.ReplaceAll(equipment, "Ring of ", "")
	if !containsStr(c.Loot.Items, equipment) {
		SendToConsole(equipment + " " + strings.Join(c.Loot.Items, " ") + "\n")
		return ""
	}
	kind, subtype, _ := PQItemType(equipment)
	oldequip := ""
	if kind == "ring" {
		for rk := range D.Magic.Ring {
			if strings.EqualFold(equipment, rk) {
				equipment = rk
				break
			}
		}
		if c.Gear.Ring != "" {
			c.Skill = removeStr(c.Skill, D.Magic.Ring[c.Gear.Ring])
			c.Loot.Items = append(c.Loot.Items, c.Gear.Ring)
			oldequip = c.Gear.Ring
		}
		c.Skill = append(c.Skill, D.Magic.Ring[equipment])
		c.Gear.Ring = equipment
		c.Loot.Items = removeStr(c.Loot.Items, equipment)
	} else {
		newRating := PQItemRating(kind, subtype, equipment)
		slot := &c.Gear.Armor
		if kind == "weapon" {
			slot = &c.Gear.Weapon
		}
		if slot.Name != "" {
			c.Loot.Items = append(c.Loot.Items, slot.Name)
			oldequip = slot.Name
		}
		slot.Name = equipment
		slot.Rating = newRating
		c.Loot.Items = removeStr(c.Loot.Items, equipment)
	}
	c.Combat.Atk = [2]int{c.Gear.Weapon.Rating, c.Stats[0]}
	c.Combat.Dfn = [2]int{c.Gear.Armor.Rating, c.Stats[1]}
	return oldequip
}

func containsStr(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func removeStr(s []string, x string) []string {
	for i, v := range s {
		if v == x {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}

// CompleteQuest grants exp + gold and resets quest item.
func (c *Character) CompleteQuest(experience, gold int) {
	c.Loot.Quest = ""
	c.Level[0] += experience
	c.Loot.GP += gold
	c.QuestStatus = "active"
}

// SellLot removes count items, adding value/2 gp. (kept name SellLoot)
func (c *Character) SellLoot(sell string, count int) bool {
	lowitems := make([]string, len(c.Loot.Items))
	for i, x := range c.Loot.Items {
		lowitems[i] = strings.ToLower(x)
	}
	if !containsStr(lowitems, strings.ToLower(sell)) {
		return false
	}
	value := PQItemWorth(sell) / 2
	if value < 1 {
		value = 1
	}
	var loot []string
	sorted := append([]string{}, c.Loot.Items...)
	sort.Strings(sorted)
	for _, j := range sorted {
		if strings.EqualFold(sell, j) && count > 0 {
			c.Loot.GP += value
			count--
		} else {
			loot = append(loot, j)
		}
	}
	c.Loot.Items = loot
	return true
}

// BuyLoot adds item, subtracts cost.
func (c *Character) BuyLoot(buy string, cost int) {
	c.Loot.Items = append(c.Loot.Items, TitleCase(buy))
	c.Loot.GP -= cost
}

// DefeatEnemy grants exp + loot, clears temp.
func (c *Character) DefeatEnemy(exp int, loot LootBag) {
	c.Temp.Reset()
	c.Level[0] += exp
	keys := make([]string, 0, len(loot))
	for k := range loot {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := loot[k]
		if k == "gp" {
			c.Loot.GP += asInt(v)
		} else if k == "quest" {
			if c.Loot.Quest == "" {
				c.Loot.Quest = asStr(v)
			}
		} else if s, ok := v.(string); ok && s != "" {
			c.Loot.Items = append(c.Loot.Items, s)
		}
	}
}

func asInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(x)
		return n
	}
	return 0
}

func asStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
