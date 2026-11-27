package quest

import "strings"

// ---- puzzles (pq_puzzle.py) ----

var pqStats = map[string]int{"Attack": 0, "Defense": 1, "Reflexes": 2, "Fortitude": 3, "Mind": 4, "Skill": 5}
var trialOrder = []string{"Attack", "Defense", "Reflexes", "Fortitude", "Mind", "Skill"}
var trialOrdinal = []string{"first", "second", "third"}

type Puzzle struct {
	Char        *Character
	Answer      string
	Riddle      string
	RiddleGuess int
	Riches      string
	NumCode     string
	NumGuess    int
	Gold        int
	Damage      int
	TrialNum    int
	Knowledge   int
	Thing       string
	Choice      string
	Finished    bool
}

func NewPuzzle(lvl int, character *Character) *Puzzle {
	r := Riddlegen(1).([2]string)
	p := &Puzzle{
		Char:        character,
		Answer:      r[0],
		Riddle:      r[1],
		RiddleGuess: 3,
		NumGuess:    10,
		TrialNum:    lvl,
		Knowledge:   lvl / 2,
		Thing:       Choice([]string{"mysterious dark spirit", "regal sphinx", "magic mirror", "blind oracle"}),
	}
	// riches: pick a non-gp treasure
	var riches []string
	for {
		treasure := PQTreasuregen(lvl + 2)
		if treasure.Armor != "" {
			riches = append(riches, treasure.Armor)
		}
		if treasure.Weapon != "" {
			riches = append(riches, treasure.Weapon)
		}
		if treasure.Ring != "" {
			riches = append(riches, treasure.Ring)
		}
		if len(riches) > 0 {
			break
		}
	}
	p.Riches = Choice(riches)
	if s, ok := Numgen(4, 1).(string); ok {
		p.NumCode = s
	}
	p.Gold = 0
	for i := 0; i < lvl; i++ {
		p.Gold += RandInt(1, 100)
	}
	return p
}

func (p *Puzzle) PuzzleInit() {
	msg1 := "Exploring the depths of the Dungeon, you encounter a " + p.Thing + " in a lonely room."
	if p.Thing == "magic mirror" {
		msg1 += " A sinister face materializes in its murky surface, looking directly at you."
	} else {
		msg1 += " The " + p.Thing + " addresses you."
	}
	msg2 := Ansi.Bold() + " 'Welcome to the Dungeon, adventurer. Portents have foreshadowed your coming. I am here to aid you on your journey, should you prove worthy. I offer you choices three: you may play a game, for Gold; solve a riddle, for Riches; or undergo a Trial of Being, for Knowledge. Choose your prize, and choose well.'" + Ansi.End()
	msg3 := "(Your choices are Gold, Riches, Knowledge, or Skip.)"
	SendToConsole(WordWrap(msg1+msg2, 70) + "\n" + msg3 + "\n")
	choice := ChooseFromList("Choice> ", []string{"gold", "riches", "knowledge", "skip"}, false, p.Char, []string{"sheet", "help", "equip"})
	p.Choice = choice
	switch choice {
	case "gold":
		msg := "The " + p.Thing + " nods approvingly. " + Ansi.Bold() + "'You have chosen the game; here are the rules. I have selected a set of four digits, in some order. You have 10 chances to guess the digits, in the correct order. If you are polite, I may be persuaded to give you a hint... Now, begin; you have 10 chances remaining.'" + Ansi.End()
		SendToConsole(WordWrap(msg, 70) + "\n(Guess should be ####)\n")
		p.CheckNumguess()
	case "riches":
		msg := "The " + p.Thing + " nods slowly. " + Ansi.Bold() + "'You have chosen the riddle; here are the rules. I will tell you the riddle, which has an answer one word long. You have three chances to guess the answer. If it goes poorly, I may decide to give you a hint. Here is the riddle: "
		msg2 := "Now, begin your guess. You have three chances remaining.'" + Ansi.End()
		SendToConsole(WordWrap(msg, 70) + "\n" + WordWrap(p.Riddle, 70) + "\n" + msg2 + "\n")
		p.CheckRiddleguess()
	case "knowledge":
		msg := "The " + p.Thing + "'s face spreads in a predatory smile. " + Ansi.Bold() + "'As you wish. The Trial consists of three tests; if you succeed at all three, you will be rewarded. The first test will begin... now.'" + Ansi.End()
		SendToConsole(WordWrap(msg, 70) + "\n")
		p.TrialOfBeing()
	case "skip":
		p.Failure()
	}
}

func (p *Puzzle) Failure() {
	msg := "The " + p.Thing + " stares at you impassively. " + Ansi.Bold() + "'You have been found wanting. How disappointing.'" + Ansi.End() + " Then it vanishes, leaving no trace that this room of the dungeon was ever occupied."
	SendToConsole(WordWrap(msg, 70) + "\n")
	if p.Choice == "knowledge" && p.Damage > 0 {
		p.Char.Ouch(p.Damage)
		m := "The Trial was extremely taxing; you take " + itoa(p.Damage) + " damage"
		if p.Char.Hitpoints[0] <= 0 {
			m += "..."
			p.Char.Dead = true
			SendToConsole("Sorry, " + p.Char.PlayerName() + ", you have died. You can load from your last save, quit, or make a new character.\n\n") // original used self.char.player (bug)
		} else {
			m += ", and have " + itoa(p.Char.Hitpoints[0]) + " hit points remaining."
		}
		SendToConsole(m + "\n\n")
	}
	p.Finished = true
}

func (p *Puzzle) Success() {
	msg := "The " + p.Thing + " seems pleased. " + Ansi.Bold() + "'You have proven worthy, and now may receive your reward.'" + Ansi.End() + " Then it vanishes, leaving no trace that this room of the dungeon was ever occupied."
	SendToConsole(WordWrap(msg, 70) + "\n")
	reward := "You gain "
	if p.Choice == "gold" {
		reward += itoa(p.Gold) + " gp!"
		SendToConsole(reward + "\n\n")
		p.Char.DefeatEnemy(0, LootBag{"gp": p.Gold})
	}
	if p.Choice == "riches" {
		kind, _, _ := PQItemType(p.Riches)
		reward += "a "
		if kind == "ring" {
			reward += "Ring of "
		}
		reward += p.Riches + "!"
		SendToConsole(reward + "\n\n")
		key := kind
		if key == "" {
			key = "armor"
		}
		p.Char.DefeatEnemy(0, LootBag{key: p.Riches})
	}
	if p.Choice == "knowledge" {
		reward += itoa(p.Knowledge) + " experience!"
		SendToConsole(reward + "\n\n")
		p.Char.DefeatEnemy(p.Knowledge, LootBag{})
		if p.Char.Level[0] >= 10*p.Char.Level[1] {
			p.Char.LevelUp()
		}
	}
	p.Finished = true
}

func (p *Puzzle) TrialOfBeing() {
	sta := Sample(trialOrder, 3)
	trials := D.TrialMsgs
	for i, s := range sta {
		SendToConsole(WordWrap("The "+trialOrdinal[i]+" challenge begins. "+trials.Tests[s], 70) + "\n\n")
		result := AtkRoll([2]int{0, p.Char.Stats[pqStats[s]]}, [2]int{0, p.TrialNum}, 0, 0)
		if result < 0 {
			SendToConsole(trials.Lose[s] + "\n\n")
			p.Damage = result // original sets self.damage=result (negative); failure checks damage>0 -> no hp applied (faithful)
			p.Failure()
			return
		}
		SendToConsole(trials.Win[s] + "\n\n")
		p.Knowledge += p.TrialNum
	}
	p.Success()
}

func (p *Puzzle) CheckRiddleguess() {
	for p.RiddleGuess > 0 {
		guess := GetUserInput("Guess> ", p.Char, []string{"sheet", "equip", "help"})
		p.RiddleGuess--
		badguess := 0
		if len(strings.Fields(guess)) > 1 {
			badguess = 1
		}
		for _, i := range guess {
			if !isASCIILetter(i) {
				badguess = 2
				break
			}
		}
		if badguess != 0 {
			badguessMessage := []string{"your guess should be one word only.'", "what you said isn't even a word.'"}[badguess-1]
			SendToConsole("The " + p.Thing + " frowns. 'I do not know why you would waste a guess on that... " + badguessMessage + "\n\n")
			continue
		}
		if strings.EqualFold(guess, p.Answer) { // original guess.upper()==answer; answers are UPPERCASE keys
			p.Success()
			return
		}
		if p.RiddleGuess <= 0 {
			break
		}
		answerLength := len(p.Answer)
		pl := "s"
		if p.RiddleGuess == 1 {
			pl = ""
		}
		msg := "You have guessed incorrectly, leaving you with " + itoa(p.RiddleGuess) + " chance" + pl + " remaining. "
		msg += "Here is a hint to help you: the answer to the riddle is a single word with " + itoa(answerLength) + " letters."
		SendToConsole(msg + "\n\n")
	}
	p.Failure()
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func (p *Puzzle) CheckNumguess() {
	for p.NumGuess > 0 {
		guess := GetUserInput("Guess> ", p.Char, []string{"sheet", "equip", "help"})
		p.NumGuess--
		badguess := false
		if len(guess) != 4 {
			badguess = true
		}
		for _, i := range guess {
			if i < '0' || i > '9' {
				badguess = true
			}
		}
		if badguess {
			SendToConsole("The " + p.Thing + " frowns. 'I do not know why you would waste a guess on that.'\n\n")
			continue
		}
		copyAnswer := []byte(p.NumCode)
		copyGuess := []byte(guess)
		var correct []string
		progress := 0
		for i := 0; i < 4; i++ {
			if copyGuess[i] == copyAnswer[i] {
				correct = append(correct, "rectus")
				copyAnswer[i] = '*'
				copyGuess[i] = '*'
				progress += 2
			}
		}
		if string(copyAnswer) == "****" || progress == 8 {
			p.Success()
			return
		}
		if p.NumGuess <= 0 {
			break
		}
		for i := 0; i < 4; i++ {
			if copyGuess[i] != '*' && strings.IndexByte(string(copyAnswer), copyGuess[i]) >= 0 {
				correct = append(correct, "proxime")
				progress++
			}
		}
		ncorrect := len(correct)
		for i := 0; i < 4-ncorrect; i++ {
			correct = append(correct, "malum")
		}
		nums := []string{"", "singuli", "bini", "terni", "quaterni"}
		var hint []string
		for _, cat := range []string{"rectus", "proxime", "malum"} {
			num := countStr(correct, cat)
			if num > 0 {
				hint = append(hint, nums[num]+" "+cat)
			}
		}
		hintStr := strings.Join(hint, ", ") + "."
		progress = (progress + 1) / 2 // integer division (original Py2; Py3 fork leaked float -> progmsg[float] crash)
		progmsg := []string{
			"The " + p.Thing + " sighs. " + Ansi.Bold() + "'You are nearly as far from correct as it is possible to be. Perhaps this hint will help:",
			"The " + p.Thing + " nods slowly. " + Ansi.Bold() + "'You have some small skill at this sort of thing, it would seem. A hint to aid your progress:",
			"The " + p.Thing + " quirks an eyebrow. " + Ansi.Bold() + "'Perhaps you do not even need this hint, but I will provide it anyway:",
			"The " + p.Thing + " smiles, showing a little too many teeth. " + Ansi.Bold() + "'I am impressed -- you are nearly there. Another hint:",
		}
		var nummsg string
		if p.NumGuess > 1 {
			nummsg = "You have " + itoa(p.NumGuess) + " guesses remaining. Use them wisely.'" + Ansi.End()
		} else {
			nummsg = "You have one guess remaining. Use it wisely.'" + Ansi.End()
		}
		idx := progress
		if idx < 0 {
			idx = 0
		}
		if idx > 3 {
			idx = 3
		}
		SendToConsole(WordWrap(strings.Join([]string{progmsg[idx], hintStr, nummsg}, " "), 70) + "\n\n")
	}
	p.Failure()
}

func countStr(s []string, x string) int {
	n := 0
	for _, v := range s {
		if v == x {
			n++
		}
	}
	return n
}
