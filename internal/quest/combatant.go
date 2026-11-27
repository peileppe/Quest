package quest

// ---- combatant abstraction (replaces Python duck-typing / hasattr) ----

// Temp holds transient combat state. Maps keyed by stat/condition name.
type Temp struct {
	Stats     map[string]int `json:"stats"`
	StatTurns map[string]int `json:"statturns"`
	Condition map[string]int `json:"condition"`
}

func NewTemp() Temp {
	return Temp{Stats: map[string]int{}, StatTurns: map[string]int{}, Condition: map[string]int{}}
}

func (t *Temp) Reset() {
	t.Stats = map[string]int{}
	t.StatTurns = map[string]int{}
	t.Condition = map[string]int{}
}

// CombatBlock holds initiative + attack/defense ranges.
type CombatBlock struct {
	Initiative int    `json:"initiative"`
	Atk        [2]int `json:"atk"`
	Dfn        [2]int `json:"dfn"`
}

// Combatant is implemented by *Character and *Enemy. (Go has no hasattr/duck typing.)
type Combatant interface {
	IsPlayer() bool
	DisplayName() string
	PlayerName() string

	Ouch(dmg int)
	Huh(dmg int)
	Cure(heal int)
	HP() (cur, max int)
	SP() (cur, max int)

	Stat(i int) int
	StatArr() [6]int
	LevelNum() int
	SkillList() []string
	HasSkill(s string) bool

	CombatStats() *CombatBlock
	TempPtr() *Temp
	TempBonus(stats []string, bonus, turns int)
}

func statBonus(t *Temp, key string) int { return t.Stats[key] }

func tempBonus(t *Temp, stats []string, bonus, turns int) {
	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}
	for _, s := range stats {
		// original checks existing temp then takes larger magnitude with same sign; we use stats map (fixed).
		if cur, ok := t.Stats[s]; ok {
			sign := 1
			if bonus < 0 {
				sign = -1
			}
			if abs(cur) >= abs(bonus) {
				bonus = sign * abs(cur)
			} else {
				bonus = sign * abs(bonus)
			}
		}
		t.Stats[s] = bonus
		t.StatTurns[s] = turns
	}
}
