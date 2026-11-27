package quest

import (
	"strconv"
	"strings"
)

// ---- skills (pq_skills.py) ----

type SkillResult struct {
	Hit    bool
	Damage int
}

type SkillFunc func(user, target Combatant) SkillResult

func atkStat(u Combatant) int { return u.TempPtr().Stats["Attack"] }
func dfnStat(u Combatant) int { return u.TempPtr().Stats["Defense"] }
func sklStat(u Combatant) int { return u.TempPtr().Stats["Skill"] }
func refStat(u Combatant) int { return u.TempPtr().Stats["Reflexes"] }
func frtStat(u Combatant) int { return u.TempPtr().Stats["Fortitude"] }
func mndStat(u Combatant) int { return u.TempPtr().Stats["Mind"] }

func youAre(u Combatant) string {
	if u.IsPlayer() {
		return "You are "
	}
	return "The monster is "
}
func monAre(u Combatant) string {
	if u.IsPlayer() {
		return "The monster is "
	}
	return "You are "
}

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Active skills

func pqSmite(user, target Combatant) SkillResult {
	atk := user.CombatStats().Atk // value copy; original mutates aliasing list (bug); Go fixes it
	atk[1] += RandInt(1, user.Stat(5))
	hit := AtkRoll(atk, target.CombatStats().Dfn, atkStat(user), dfnStat(target))
	return SkillResult{hit > 0, hit}
}

func pqCure(user, target Combatant) SkillResult {
	cure := RandInt(1, user.Stat(5)+user.TempPtr().Stats["Skill"]) + user.LevelNum()
	user.Cure(cure)
	hit := AtkRoll(user.CombatStats().Atk, target.CombatStats().Dfn, atkStat(user), dfnStat(target))
	targstring := "The monster is "
	if user.IsPlayer() {
		targstring = "You are "
	}
	SendToConsole(targstring + "cured for " + itoa(cure) + " hp! An attack follows.\n")
	return SkillResult{hit > 0, hit}
}

func pqTrip(user, target Combatant) SkillResult {
	hit := AtkRoll(user.CombatStats().Atk, target.CombatStats().Atk, atkStat(user), target.TempPtr().Stats["Attack"])
	if hit > 0 {
		hit = maxi(hit/2, 1)
		SendToConsole(monAre(user) + "tripped!\n")
		target.TempPtr().Condition["tripped"] = 2
		debuff := maxi(0, Choice6(0, user.Stat(5))+sklStat(user))
		target.TempBonus([]string{"Attack"}, debuff, 4)
	}
	return SkillResult{hit > 0, hit}
}

func pqMissile(user, target Combatant) SkillResult {
	numMissile := user.LevelNum()/3 + 1
	targstring := "You send "
	if !user.IsPlayer() {
		targstring = "The monster sends "
	}
	SendToConsole(targstring + itoa(numMissile) + " missiles!\n")
	hit := 0
	for i := 0; i < numMissile; i++ {
		hit += maxi(0, AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(2)}, sklStat(user), target.TempPtr().Stats["Reflex"]))
	}
	return SkillResult{hit > 0, hit}
}

func pqDoublestrike(user, target Combatant) SkillResult {
	hit1 := maxi(0, AtkRoll(user.CombatStats().Atk, target.CombatStats().Dfn, atkStat(user)-2, dfnStat(target)))
	hit2 := maxi(0, AtkRoll(user.CombatStats().Atk, target.CombatStats().Dfn, atkStat(user)-2, dfnStat(target)))
	hit := hit1 + hit2
	return SkillResult{hit > 0, hit}
}

func pqBackstab(user, target Combatant) SkillResult {
	check := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(3)}, sklStat(user), frtStat(target))
	hit := AtkRoll(user.CombatStats().Atk, target.CombatStats().Dfn, atkStat(user), dfnStat(target))
	if hit > 0 && check > 0 {
		return SkillResult{true, hit * 2}
	}
	return SkillResult{hit > 0, hit}
}

func pqRage(user, target Combatant) SkillResult {
	hit := AtkRoll(user.CombatStats().Atk, target.CombatStats().Dfn, atkStat(user)+user.Stat(5), dfnStat(target))
	user.TempBonus([]string{"Defense"}, -2, 4)
	return SkillResult{hit > 0, hit}
}

func pqPoison(user, target Combatant) SkillResult {
	cur, max := target.HP()
	hit := 0
	if cur < max {
		hit = user.Stat(5)
	}
	return SkillResult{hit > 0, hit}
}

func pqPetrify(user, target Combatant) SkillResult {
	hit1 := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(3)}, sklStat(user), frtStat(target))
	hit2 := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(3)}, sklStat(user), frtStat(target))
	hit3 := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(3)}, sklStat(user), frtStat(target))
	hit := hit1 > 0 && hit2 > 0 && hit3 > 0
	damage := 0
	if hit {
		damage, _ = user.HP()
	}
	return SkillResult{hit, damage}
}

func pqCharm(user, target Combatant) SkillResult {
	hit1 := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(4)}, sklStat(user), mndStat(target))
	hit2 := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(4)}, sklStat(user), mndStat(target))
	if hit1 > 0 && hit2 > 0 {
		SendToConsole(monAre(user) + "charmed!\n")
		target.TempPtr().Condition["charmed"] = 4
		return SkillResult{true, 0}
	}
	return SkillResult{false, 0}
}

func pqEntangle(user, target Combatant) SkillResult {
	hit := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(2)}, sklStat(user), refStat(target))
	if hit > 0 {
		SendToConsole(monAre(user) + "entangled!\n")
		target.TempPtr().Condition["entangled"] = 4
		target.TempBonus([]string{"Attack", "Defense"}, -hit, 4)
		return SkillResult{true, 0}
	}
	return SkillResult{false, 0}
}

func pqFear(user, target Combatant) SkillResult {
	hit := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(4)}, sklStat(user), mndStat(target))
	if hit > 0 {
		hit = maxi(1, hit/2)
		SendToConsole(monAre(user) + "frightened!\n")
		target.TempBonus([]string{"Attack", "Defense"}, -hit, 4) // original `" Defense"` typo fixed
		return SkillResult{true, 0}
	}
	return SkillResult{false, 0}
}

func pqDominate(user, target Combatant) SkillResult {
	affect := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(4)}, sklStat(user), mndStat(target))
	if affect > 0 {
		hit := AtkRoll(target.CombatStats().Atk, target.CombatStats().Dfn, target.TempPtr().Stats["Attack"]+affect, dfnStat(target))
		targstring := monAre(user) + "dominated, and attack"
		if user.IsPlayer() {
			targstring += "s itself!"
		} else {
			targstring += " yourself!"
		}
		SendToConsole(targstring + "\n")
		return SkillResult{hit > 0, hit}
	}
	return SkillResult{affect > 0, 0}
}

func pqConfusion(user, target Combatant) SkillResult {
	affect := AtkRoll([2]int{0, user.Stat(4)}, [2]int{0, target.Stat(4)}, mndStat(user), mndStat(target))
	if affect > 0 {
		damage := maxi(0, Choice6(1, user.Stat(5))+sklStat(user))
		pl := ""
		if user.IsPlayer() {
			pl = "s"
		}
		SendToConsole(monAre(user) + "confused, and lose" + pl + " " + itoa(damage) + " skill points!\n")
		target.Huh(damage)
	}
	return SkillResult{affect > 0, 0}
}

func pqEvade(user, target Combatant) SkillResult {
	targstring := "You feel "
	if !user.IsPlayer() {
		targstring = "The monster feels "
	}
	SendToConsole(targstring + "more evasive!\n")
	user.TempBonus([]string{"Defense"}, user.Stat(5), 4)
	return SkillResult{true, 0}
}

func pqAcidspray(user, target Combatant) SkillResult {
	hit := AtkRoll([2]int{0, user.Stat(3)}, target.CombatStats().Dfn, user.TempPtr().Stats["Fortitude"], dfnStat(target))
	if hit > 0 {
		debuff := maxi(hit/2, 1)
		SendToConsole(monAre(user) + "sprayed with acid!\n")
		target.TempBonus([]string{"Defense"}, debuff, 4) // original passes positive debuff (kept faithful)
	}
	return SkillResult{hit > 0, hit}
}

func pqTelekinesis(user, target Combatant) SkillResult {
	affect := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(3)}, sklStat(user), target.TempPtr().Stats["Reflexes"])
	if affect > 0 {
		hit := AtkRoll(target.CombatStats().Atk, target.CombatStats().Dfn, target.TempPtr().Stats["Attack"]+affect, dfnStat(target))
		targstring := monAre(user) + "manipulated, and attack"
		if user.IsPlayer() {
			targstring += "s itself!"
		} else {
			targstring += " yourself!"
		}
		SendToConsole(targstring + "\n")
		return SkillResult{hit > 0, hit}
	}
	return SkillResult{affect > 0, 0}
}

var prismEffects = []string{"blunted", "diminished", "made sluggish", "weakened", "befuddled", "disconcerted"}
var reverseStats = map[int]string{0: "Attack", 1: "Defense", 2: "Reflexes", 3: "Fortitude", 4: "Mind", 5: "Skill"}

func pqPrismspray(user, target Combatant) SkillResult {
	statpick := Choice6(0, 5)
	affect := AtkRoll([2]int{0, user.Stat(5)}, [2]int{0, target.Stat(statpick)}, sklStat(user), target.TempPtr().Stats[reverseStats[statpick]])
	if affect > 0 {
		SendToConsole(monAre(user) + prismEffects[statpick] + "!\n")
		target.TempBonus([]string{reverseStats[statpick]}, -affect, 4)
	}
	return SkillResult{affect > 0, 0}
}

func pqBurn(user, target Combatant) SkillResult {
	hit := AtkRoll(user.CombatStats().Atk, [2]int{0, target.Stat(3)}, atkStat(user), target.TempPtr().Stats["Reflexes"])
	if hit > 0 {
		if _, burning := target.TempPtr().Condition["burning"]; !burning {
			SendToConsole(monAre(user) + "burning!\n")
			target.TempPtr().Condition["burning"] = 4
		}
	}
	return SkillResult{hit > 0, hit}
}

func pqLeech(user, target Combatant) SkillResult {
	hit := AtkRoll(user.CombatStats().Atk, [2]int{0, target.Stat(3)}, atkStat(user), frtStat(target))
	if hit > 0 {
		cure := maxi(hit/2, 1)
		targstring := "You drain "
		if !user.IsPlayer() {
			targstring = "The monster drains "
		}
		SendToConsole(targstring + itoa(cure) + " hit points!\n")
		user.Cure(cure)
	}
	return SkillResult{hit > 0, hit}
}

// Passive skills

func pqBardicKnowledge(user, target Combatant) {
	trigger := float64(user.LevelNum()) * 0.02
	if RandFloat() < trigger {
		var parts []string
		ts := target.StatArr()
		for i := 0; i < 6; i++ {
			parts = append(parts, PQStatsShort[i], itoa(ts[i]))
		}
		SendToConsole("You recall learning about this kind of creature!\n")
		SendToConsole("Enemy stats: " + strings.Join(parts, " ") + "\n")
	}
}

func pqTurning(user, target Combatant) {
	trigger := float64(1+3*user.LevelNum()) / float64(50+4*user.LevelNum())
	if RandFloat() < trigger {
		target.TempPtr().Condition["turned"] = 2
		targstring := "Enemy is "
		if !user.IsPlayer() {
			targstring = "You are "
		}
		SendToConsole(targstring + "turned!\n")
	}
}

func pqRegeneration(user, target Combatant) {
	regen := user.LevelNum() / 2
	if regen < 1 {
		regen = 1
	}
	user.Cure(regen)
	targstring := "You regenerate "
	if !user.IsPlayer() {
		targstring = "Enemy regenerates "
	}
	SendToConsole(targstring + itoa(regen) + " hitpoints!\n")
}

func pqShapechange(user, target Combatant) {
	stats := []string{"Attack", "Defense", "Reflexes", "Fortitude"}
	trigger := float64(user.LevelNum()) * 0.02
	if RandFloat() < trigger {
		targstring := "You change shape!"
		if !user.IsPlayer() {
			targstring = "The enemy changes shape!"
		}
		SendToConsole(targstring + "\n")
		buff := 1
		if user.LevelNum() > 1 {
			buff = RandInt(1, user.LevelNum())
		}
		user.TempBonus(stats, buff, 2)
	}
}

func pqBushido(user, target Combatant) {
	trigger := float64(user.LevelNum()) * 0.02
	if RandFloat() < trigger && len(user.TempPtr().Condition) > 0 {
		var keys []string
		for k := range user.TempPtr().Condition {
			keys = append(keys, k)
		}
		conditionRemove := Choice(keys)
		targstring := "You shug"
		if !user.IsPlayer() {
			targstring = "The enemy throws"
		}
		SendToConsole(targstring + " off the " + conditionRemove + "condition!\n")
		delete(user.TempPtr().Condition, conditionRemove)
	}
}

func pqGrace(user, target Combatant) {
	stats := []string{"Reflexes", "Fortitude", "Mind"}
	trigger := float64(user.LevelNum()) * 0.02
	if RandFloat() < trigger {
		targstring := "You glow"
		if !user.IsPlayer() {
			targstring = "The enemy glows"
		}
		SendToConsole(targstring + " with divine impetus!\n")
		buff := 1
		if user.LevelNum() > 1 {
			buff = RandInt(1, user.LevelNum())
		}
		user.TempBonus(stats, buff, 4)
	}
}

func pqSpellcraft(user, target Combatant) {} // not implemented in original
func pqStealth(user, target Combatant)    {} // not implemented in original

func pqResilience(user, target Combatant) {
	trigger := float64(1+5*user.LevelNum()) / float64(50+6*user.LevelNum())
	curHP, maxHP := user.HP()
	curSP, maxSP := user.SP()
	hpTrig := RandFloat() < trigger && curHP < maxHP
	spTrig := RandFloat() < trigger && curSP < maxSP
	targstring0 := "The enemy is "
	targstring1 := "s"
	if user.IsPlayer() {
		targstring0 = "You are "
		targstring1 = ""
	}
	effectstring := ""
	if hpTrig {
		effectstring += "1 hit point"
		user.Cure(1)
	}
	if spTrig {
		if hpTrig {
			effectstring += " and "
		}
		effectstring += "1 skill point"
		user.Huh(-1)
	}
	SendToConsole(targstring0 + "feeling very resilient, and recover" + targstring1 + " " + effectstring + "!\n")
}

func pqPrecog(user, target Combatant) {
	buff := AtkRoll([2]int{0, user.Stat(4)}, [2]int{0, target.Stat(4)}, mndStat(user), mndStat(target))
	if buff > 0 {
		targstring := "The enemy predicts your actions!"
		if user.IsPlayer() {
			targstring = "You predict the enemy's actions!"
		}
		user.TempBonus([]string{"Attack", "Defense"}, buff, 2)
		SendToConsole(targstring + "\n")
	}
}

func pqTrack(user, target Combatant) {
	trigger := 0.02 * float64(user.LevelNum())
	if RandFloat() < trigger {
		if _, ok := target.TempPtr().Condition["tracked"]; !ok {
			target.TempPtr().Condition["tracked"] = 999
			targstring := "The enemy has tracked you!"
			if user.IsPlayer() {
				targstring = "You have tracked the enemy!"
			}
			SendToConsole(targstring + "\n")
		}
	}
}

func pqUnarmed(user, target Combatant) {
	trigger := 0.02 * float64(user.LevelNum())
	if RandFloat() < trigger {
		buff := 1
		if user.Stat(5) > 1 {
			buff = RandInt(1, user.Stat(5))
		}
		user.TempBonus([]string{"Attack"}, buff, 4)
	}
}

// Skills is the active-skill library (pq_skill_library).
var Skills = map[string]SkillFunc{
	"Acidspray":       pqAcidspray,
	"Backstab":        pqBackstab,
	"Burn":            pqBurn,
	"Charm":           pqCharm,
	"Confusion":       pqConfusion,
	"Cure":            pqCure,
	"Darkness":        pqFear,
	"Dominate":        pqDominate,
	"Doublestrike":    pqDoublestrike,
	"Entangle":        pqEntangle,
	"Evade":           pqEvade,
	"Fear":            pqFear,
	"Flameblast":      pqBurn,
	"Leech":           pqLeech,
	"Missile":         pqMissile,
	"Petrify":         pqPetrify,
	"Poison":          pqPoison,
	"Prismatic Spray": pqPrismspray,
	"Rage":            pqRage,
	"Smite":           pqSmite,
	"Telekinesis":     pqTelekinesis,
	"Trip":            pqTrip,
}

// PassiveSkillFunc signature.
type PassiveSkillFunc func(user, target Combatant)

// Passives is the passive-skill library (pq_passive_skills).
var Passives = map[string]PassiveSkillFunc{
	"Bardic Knowledge": pqBardicKnowledge,
	"Bushido":          pqBushido,
	"Grace":            pqGrace,
	"Precognition":     pqPrecog,
	"Regeneration":     pqRegeneration,
	"Resilience":       pqResilience,
	"Shapechange":      pqShapechange,
	"Spellcraft":       pqSpellcraft,
	"Stealth":          pqStealth,
	"Track":            pqTrack,
	"Turning":          pqTurning,
	"Unarmed Strike":   pqUnarmed,
}

func itoa(i int) string { return strconv.Itoa(i) }
