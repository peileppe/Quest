package quest

import "quest/internal/data"

// ---- data shapes (tolerant; first 6 stats used, extra ignored) ----

type ClassInfo struct {
	Stat  []int  `json:"stat"`
	Skill string `json:"skill"`
	Ben   string `json:"ben"`
}

type RaceInfo struct {
	Stat []int  `json:"stat"`
	Ben  string `json:"ben"`
}

type MonsterInfo struct {
	Stat  []int  `json:"stat"`
	Skill string `json:"skill"`
	Flee  *bool  `json:"flee"`
}

type GearData struct {
	Armor   map[string]map[string]int    `json:"armor"`
	RArmor  map[string]map[string]string `json:"rarmor"`
	Weapon  map[string]map[string]int    `json:"weapon"`
	RWeapon map[string]map[string]string `json:"rweapon"`
}

type MagicData struct {
	Armor   map[string]map[string]int    `json:"armor"`
	RArmor  map[string]map[string]string `json:"rarmor"`
	Ring    map[string]string            `json:"ring"`
	Weapon  map[string]map[string]int    `json:"weapon"`
	RWeapon map[string]map[string]string `json:"rweapon"`
}

// trimmedStat returns exactly 6 ints (Python uses range(0,6); extra ignored).
func trimmedStat(s []int) [6]int {
	var out [6]int
	for i := 0; i < 6 && i < len(s); i++ {
		out[i] = s[i]
	}
	return out
}

// GameData holds all loaded content.
type GameData struct {
	Classes  map[string]ClassInfo
	Races    map[string]RaceInfo
	Bestiary map[string]map[string]MonsterInfo
	Gear     GearData
	Magic    MagicData

	ArtifactDict    [][]string
	Gods            []string
	HelpStrings     map[string]string
	MonsterDescDict map[string][]string
	Riddles         map[string]string
	Taverns         [][]string
	TrialMsgs       TrialMsgs
}

type TrialMsgs struct {
	Win   map[string]string `json:"win"`
	Lose  map[string]string `json:"lose"`
	Tests map[string]string `json:"tests"`
}

var D *GameData

// LoadData loads every embedded JSON once.
func LoadData() error {
	d := &GameData{}
	var err error
	must := func(name string, v any) error {
		if e := data.Load(name, v); e != nil {
			return e
		}
		return nil
	}
	if err = must("pq_classes.json", &d.Classes); err != nil {
		return err
	}
	if err = must("pq_races.json", &d.Races); err != nil {
		return err
	}
	if err = must("pq_bestiary.json", &d.Bestiary); err != nil {
		return err
	}
	if err = must("pq_gear.json", &d.Gear); err != nil {
		return err
	}
	if err = must("pq_magic.json", &d.Magic); err != nil {
		return err
	}
	if err = must("pq_artifact_dict.json", &d.ArtifactDict); err != nil {
		return err
	}
	if err = must("pq_gods_tuple.json", &d.Gods); err != nil {
		return err
	}
	if err = must("pq_help_strings.json", &d.HelpStrings); err != nil {
		return err
	}
	if err = must("pq_monster_description_dict.json", &d.MonsterDescDict); err != nil {
		return err
	}
	if err = must("pq_riddle_dict.json", &d.Riddles); err != nil {
		return err
	}
	if err = must("pq_taverns_tuple.json", &d.Taverns); err != nil {
		return err
	}
	if err = must("pq_trialmsg.json", &d.TrialMsgs); err != nil {
		return err
	}
	D = d
	return nil
}

// PQStatsShort maps stat index to short name.
var PQStatsShort = map[int]string{0: "Atk", 1: "Def", 2: "Ref", 3: "Frt", 4: "Mnd", 5: "Skl"}

// PQStatsLong maps stat index to full name.
var PQStatsLong = map[int]string{0: "Attack", 1: "Defense", 2: "Reflexes", 3: "Fortitude", 4: "Mind", 5: "Skill"}

// PQFeats maps feat name to stat index (-1 = initiative).
var PQFeats = map[string]int{
	"PowerAttack":        0,
	"StoutDefense":       1,
	"LightningReflexes":  2,
	"Toughness":          3,
	"IronWill":           4,
	"Prodigy":            5,
	"ImprovedInitiative": -1,
}

// PQDragonSkill maps dragon color to skill.
var PQDragonSkill = map[string]string{
	"Bronze": "Evade", "Gold": "Smite", "Blue": "Backstab", "Silver": "Cure",
	"Brass": "Charm", "Green": "Entangle", "Red": "Rage", "Force": "Missile",
	"Mercury": "Doublestrike", "Crystal": "Dominate", "Black": "Poison",
	"White": "Flee", "Bone": "Fear", "Stone": "Petrify",
}

// PQValue maps armor/weapon rating (0..8) to gold value.
var PQValue = []int{1, 10, 100, 500, 1000, 5000, 10000, 50000, 100000}
