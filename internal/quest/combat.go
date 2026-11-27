package quest

import (
	"sort"
	"strings"
)

// ---- combat (pq_combat.py) ----

// Combat is one combat encounter (PQ_Combat).
type Combat struct {
	Enemy     *Enemy
	Turn      int
	Char      *Character
	TurnOrder [2]string
	Done      bool
}

// NewCombat builds a combat; enemy nil => generate. Computes initiative.
func NewCombat(lvl int, char *Character, enemy *Enemy) *Combat {
	c := &Combat{Turn: -1, Char: char, TurnOrder: [2]string{"monster", "player"}}
	if enemy == nil {
		e := NewEnemy()
		e.Gen(lvl)
		c.Enemy = e
	} else {
		c.Enemy = enemy
	}
	initiativeDifferential := AtkRoll([2]int{0, char.Stats[2]}, [2]int{0, c.Enemy.Stats[2]}, char.Combat.Initiative, 0)
	if initiativeDifferential > 0 {
		c.TurnOrder = [2]string{"player", "monster"}
	} else if initiativeDifferential == 0 {
		if char.Stats[2] > c.Enemy.Stats[2] {
			c.TurnOrder = [2]string{"player", "monster"}
		} else if char.Stats[2] == c.Enemy.Stats[2] {
			if containsStr(char.Feats, "ImprovedInitiative") { // original misspelled 'ImprovedInititiative'
				c.TurnOrder = [2]string{"player", "monster"}
			} else if RandInt(0, 1) == 1 {
				c.TurnOrder = [2]string{"player", "monster"}
			}
		}
	}
	return c
}

// RemoveExpired decrements then removes expired keys; optionally also from `also`.
func RemoveExpired(counterdict map[string]int, also map[string]int) {
	var expired []string
	for k := range counterdict {
		counterdict[k]--
		if counterdict[k] <= 0 {
			expired = append(expired, k)
		}
	}
	for _, k := range expired {
		delete(counterdict, k)
		if also != nil {
			delete(also, k)
		}
	}
}

func (c *Combat) BeHit(target Combatant, dmg int) bool {
	target.Ouch(dmg)
	cur, _ := target.HP()
	if target.IsPlayer() {
		SendToConsole(Ansi.Bold() + "Ouch! You're bleeding, maybe a lot. You take " + itoa(dmg) + " damage, and have " + itoa(cur) + " hit points remaining." + Ansi.End() + "\n")
	} else {
		SendToConsole(Ansi.Bold() + "A hit! A very palpable hit! You deal " + itoa(dmg) + " damage." + Ansi.End() + "\n")
	}
	if cur <= 0 {
		c.Death(target)
		return true
	}
	return false
}

func (c *Combat) Death(target Combatant) {
	if target == Combatant(c.Char) {
		SendToConsole("Sorry, " + c.Char.PlayerName() + ", you have died. You can load from your last save, quit, or make a new character.\n")
		c.Char.Temp.Reset()
		c.Char.Dead = true
		c.Done = true
		return
	}
	if target == Combatant(c.Enemy) {
		SendToConsole(Ansi.Bold() + "You have defeated the " + c.Enemy.Name + "!" + Ansi.End() + "\n")
		c.WinCombat()
	}
}

func (c *Combat) AttackEnemy(user, target Combatant) {
	if _, charmed := user.TempPtr().Condition["charmed"]; charmed {
		targstring := "The monster is "
		if user.IsPlayer() {
			targstring = "You are "
		}
		SendToConsole(targstring + "charmed, and cannot attack!\n")
		return
	}
	hit := AtkRoll(user.CombatStats().Atk, target.CombatStats().Dfn, atkStat(user), dfnStat(target))
	if hit > 0 {
		c.BeHit(target, hit)
	} else {
		SendToConsole("The attack is unsuccessful.\n")
	}
}

func (c *Combat) UseSkill(skill string, user, target Combatant) {
	if !user.HasSkill(skill) {
		SendToConsole("You don't have that skill...\n")
		return
	}
	if cur, _ := user.SP(); cur == 0 {
		SendToConsole("Not enough skill points remaining to use that skill...\n")
		return
	}
	if _, charmed := user.TempPtr().Condition["charmed"]; charmed {
		targstring := "The monster is "
		if user.IsPlayer() {
			targstring = "You are "
		}
		SendToConsole(targstring + "charmed, and cannot use skills!\n")
		return
	}
	user.Huh(1) // user.skillpoints[0] -= 1

	if skill == "Flee" { // escape from combat
		targstring := "The monster is "
		if user.IsPlayer() {
			targstring = "You are "
		}
		SendToConsole(targstring + "running away!\n")
		c.RunAway(user, 1.0)
		c.Done = true
		return
	}
	fn, ok := Skills[skill]
	if !ok {
		SendToConsole("You don't have that skill...\n")
		return
	}
	hit := fn(user, target)
	if hit.Hit && hit.Damage > 0 {
		c.BeHit(target, hit.Damage)
	} else if !hit.Hit {
		targstring := "the enemy."
		if target.IsPlayer() {
			targstring = "you."
		}
		SendToConsole("The " + skill + " failed to affect " + targstring + "\n")
	}
}

func (c *Combat) WinCombat() {
	c.Char.DefeatEnemy(c.Enemy.Level[1], c.Enemy.Treasure)
	exp := c.Enemy.Level[1]
	SendToConsole(Ansi.Bold() + "You receive " + itoa(exp) + " experience." + Ansi.End() + "\n")
	treasure := c.Enemy.Treasure
	msg := "In the monster's lair, you find: "
	var loot []string
	keys := make([]string, 0, len(treasure))
	for k := range treasure {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := treasure[k]
		if isTruthy(v) {
			if k == "gp" {
				loot = append(loot, itoa(asInt(v))+" gp")
			} else if k == "ring" {
				loot = append(loot, "a Ring of "+asStr(v))
			} else if k == "quest" {
				loot = append(loot, asStr(v))
				c.Char.QuestStatus = "complete"
			} else {
				loot = append(loot, "a "+asStr(v))
			}
		}
	}
	lootStr := "Nothing!"
	if len(loot) > 0 {
		lootStr = strings.Join(loot, ", ") + "."
	}
	SendToConsole(msg + Ansi.Bold() + lootStr + Ansi.End() + "\n")
	if c.Char.Level[0] >= c.Char.Level[1]*10 {
		c.Char.LevelUp()
	}
	c.Done = true
}

func isTruthy(v any) bool {
	switch x := v.(type) {
	case string:
		return x != ""
	case int:
		return x != 0
	case nil:
		return false
	}
	return true
}

func (c *Combat) RunAway(who Combatant, chance float64) bool {
	var condition []string
	for _, k := range []string{"entangled", "tripped", "tracked"} {
		if _, ok := who.TempPtr().Condition[k]; ok {
			condition = append(condition, k)
		}
	}
	targstring := "The monster is "
	if who.IsPlayer() {
		targstring = "You are "
	}
	if len(condition) > 0 {
		SendToConsole(targstring + condition[0] + ", and cannot flee!\n")
		return false
	}
	if RandFloat() < chance {
		if who.IsPlayer() {
			SendToConsole("You successfully exercise your valor, vis a vis discretion.\n")
		} else {
			SendToConsole("Your enemy turns tail and books it back into the dungeon.\n")
		}
		c.Done = true
		return true
	}
	if who.IsPlayer() {
		SendToConsole("You try to run, but the enemy boxes you in.\n")
	} else {
		SendToConsole("You prevent your enemy from skedaddling.\n")
	}
	return false
}

func (c *Combat) PCTurn() {
	var available []string
	if cur, _ := c.Char.SP(); cur > 0 {
		msg := Ansi.Bold() + "Attack, " + strings.Join(c.Char.Skill, ", ") + ", Run Away, or Equip?" + Ansi.End()
		available = append(append([]string{}, c.Char.Skill...), "Attack", "Run Away", "Equip")
		SendToConsole(WordWrap(msg, 70) + "\n")
	} else {
		SendToConsole("You are out of skill points! Attack, Run Away, or Equip?\n")
		available = []string{"Attack", "Run Away", "Equip"}
	}
	action := ChooseFromList("Action> ", available, false, c.Char, []string{"sheet", "help"})
	switch {
	case action == "Attack":
		c.AttackEnemy(c.Char, c.Enemy)
	case action == "Run Away":
		c.RunAway(c.Char, 0.5)
	case action == "Equip":
		c.Char.Equip()
	default:
		if c.Char.HasSkill(action) {
			c.UseSkill(action, c.Char, c.Enemy)
		}
	}
}

func (c *Combat) MonsterTurn() {
	c.Enemy.Skillcounter--
	curHP, maxHP := c.Enemy.HP()
	hitpointratio := float64(curHP) / float64(maxHP)
	if c.Enemy.Flee && c.Enemy.Skillpoints[0] <= 0 && hitpointratio < 0.1 && RandFloat() < float64(7+c.Enemy.Stats[4])/100.0 {
		c.RunAway(c.Enemy, 0.5)
		return
	}
	skillcheck1 := c.Enemy.Skillpoints[0] > 0
	var skillsOK []bool
	skillsOK = append(skillsOK, c.Enemy.Skill == "Petrify" && c.Enemy.Skillcounter < -3)
	skillsOK = append(skillsOK, c.Enemy.Skill == "Flee" && c.Turn >= 2)
	skillsOK = append(skillsOK, c.Enemy.Skill == "Poison" && c.Turn >= 2 && c.Char.Hitpoints[0] < c.Char.Hitpoints[1])
	if c.Enemy.Skillcounter < 0 {
		var avail []string
		for _, v := range PQDragonSkill {
			avail = append(avail, v)
		}
		avail = removeStr(avail, "Petrify")
		avail = removeStr(avail, "Flee")
		avail = removeStr(avail, "Poison")
		skillsOK = append(skillsOK, containsStr(avail, c.Enemy.Skill))
	}
	sum := 0
	for _, b := range skillsOK {
		if b {
			sum++
		}
	}
	if sum > 0 && skillcheck1 {
		SendToConsole("The enemy uses " + Ansi.Underline() + c.Enemy.Skill + Ansi.End() + "!\n")
		c.Enemy.ResetSkillcounter()
		c.UseSkill(c.Enemy.Skill, c.Enemy, c.Char)
	} else {
		SendToConsole("It tries to cause you bodily harm!\n")
		c.AttackEnemy(c.Enemy, c.Char)
	}
}

// AdvanceTurn runs the combat loop until done.
func (c *Combat) AdvanceTurn() {
	for !c.Done {
		c.Turn++
		whos := c.TurnOrder[c.Turn%2]
		RemoveExpired(c.Char.Temp.StatTurns, c.Char.Temp.Stats)
		RemoveExpired(c.Char.Temp.Condition, nil)
		RemoveExpired(c.Enemy.Temp.StatTurns, c.Enemy.Temp.Stats)
		RemoveExpired(c.Enemy.Temp.Condition, nil)
		if whos == "monster" {
			c.MonsterTurn()
		} else {
			c.PCTurn()
		}
	}
}
