package quest

import (
	"strconv"
	"strings"
)

// ---- equipment (pq_equipment.py) ----

// Treasure is loot returned by PQTreasuregen / enemy rewards. "" / 0 = none.
type Treasure struct {
	Armor  string `json:"armor"`
	Weapon string `json:"weapon"`
	Ring   string `json:"ring"`
	GP     int    `json:"gp"`
	Quest  string `json:"quest,omitempty"`
}

// PQItemType returns (kind, subtype, ok). kind = "armor"|"weapon"|"ring".
func PQItemType(item string) (kind, subtype string, ok bool) {
	lower := strings.ToLower(item)
	for ring := range D.Magic.Ring {
		if lower == strings.ToLower(ring) {
			return "ring", "", true
		}
	}
	type gearEntry struct{ name, kind, sub string }
	var gearList []gearEntry
	for j, sub := range D.Gear.Armor {
		for k := range sub {
			gearList = append(gearList, gearEntry{k, "armor", j})
		}
	}
	for j, sub := range D.Gear.Weapon {
		for k := range sub {
			gearList = append(gearList, gearEntry{k, "weapon", j})
		}
	}
	for _, word := range strings.Fields(item) {
		wl := strings.ToLower(word)
		for _, g := range gearList {
			if wl == strings.ToLower(g.name) {
				return g.kind, g.sub, true
			}
		}
	}
	return "", "", false
}

// PQItemRating sums gear + magic ratings for each whitespace-separated word (case-sensitive, like original).
func PQItemRating(kind, subtype, item string) int {
	rating := 0
	var gearSub, magicSub map[string]int
	if kind == "armor" {
		gearSub = D.Gear.Armor[subtype]
		magicSub = D.Magic.Armor[subtype]
	} else {
		gearSub = D.Gear.Weapon[subtype]
		magicSub = D.Magic.Weapon[subtype]
	}
	for _, word := range strings.Fields(item) {
		rating += gearSub[word] + magicSub[word]
	}
	return rating
}

// PQItemWorth returns store value; ring=3000; unknown=0; rating clamped to table.
func PQItemWorth(item string) int {
	kind, subtype, ok := PQItemType(item)
	if !ok {
		return 0
	}
	if kind == "ring" {
		return 3000
	}
	rating := PQItemRating(kind, subtype, item)
	if rating < 0 {
		rating = 0
	}
	if rating >= len(PQValue) {
		rating = len(PQValue) - 1
	}
	return PQValue[rating]
}

func randKeysStr(m map[string]map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func randKeysInt(m map[string]map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

// PQTreasuregen generates random chest/monster treasure by dungeon level.
func PQTreasuregen(level int) Treasure {
	t := Treasure{}
	t.GP = RandInt(0, 10*level)

	if RandInt(1, 10) <= level { // armor
		itemtype := Choice(randKeysStr(D.Gear.RArmor))
		maxRating := level / 2
		if maxRating > 5 {
			maxRating = 5
		}
		rating := 0
		if maxRating >= 1 {
			rating = RandInt(0, maxRating)
		}
		magic := ""
		if RandInt(1, 10) <= level {
			maxMagic := level / 3
			if maxMagic > 3 {
				maxMagic = 3
			}
			if m := D.Magic.RArmor[itemtype][strconv.Itoa(RandInt(0, maxMagic))]; m != "" {
				magic = m + " "
			}
		}
		t.Armor = magic + D.Gear.RArmor[itemtype][strconv.Itoa(rating)]
	}

	if RandInt(1, 10) <= level { // weapon
		itemtype := Choice(randKeysStr(D.Gear.RWeapon))
		maxRating := level / 2
		if maxRating > 5 {
			maxRating = 5
		}
		rating := 0
		if maxRating >= 1 {
			rating = RandInt(0, maxRating)
		}
		magic := ""
		if RandInt(1, 10) <= level {
			maxMagic := level / 3
			if maxMagic > 3 {
				maxMagic = 3
			}
			if m := D.Magic.RWeapon[itemtype][strconv.Itoa(RandInt(0, maxMagic))]; m != "" {
				magic = m + " "
			}
		}
		t.Weapon = magic + D.Gear.RWeapon[itemtype][strconv.Itoa(rating)]
	}

	if RandInt(3, 15) <= level { // ring
		keys := make([]string, 0, len(D.Magic.Ring))
		for k := range D.Magic.Ring {
			keys = append(keys, k)
		}
		t.Ring = Choice(keys)
	}
	return t
}
