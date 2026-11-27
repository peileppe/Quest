package quest

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// ---- RPG instance (pq_rpg.py) ----

type RPG struct {
	Character       *Character `json:"character"`
	PlayerName      string     `json:"player_name"`
	QuestLevel      int        `json:"questlevel"`
	DungeonLevel    int        `json:"dungeonlevel"`
	MaxDungeonLevel int        `json:"maxdungeonlevel"`
	Quest           *Quest     `json:"quest"`
	Store           []string   `json:"store"`
	Whereareyou     string     `json:"whereareyou"`
	ShrineXP        int        `json:"shrinexp"`
	ShrineGP        int        `json:"shrinegp"`
	Gods            [2]string  `json:"gods"`

	Combat *Combat `json:"-"`
	Puzzle *Puzzle `json:"-"`
}

func NewRPG(player string) *RPG {
	r := &RPG{
		PlayerName:      player,
		QuestLevel:      0,
		DungeonLevel:    1,
		MaxDungeonLevel: 1,
		Whereareyou:     "Town",
		Gods:            [2]string{"", ""},
	}
	r.Character = NewCharacter(r)
	r.Store = []string{randArmorZero(), randWeaponZero()}
	return r
}

func randArmorZero() string {
	return D.Gear.RArmor[Choice(randKeysStr(D.Gear.RArmor))]["0"]
}
func randWeaponZero() string {
	return D.Gear.RWeapon[Choice(randKeysStr(D.Gear.RWeapon))]["0"]
}

// NewChar re-initializes for a new character.
func (r *RPG) NewChar() {
	r.Character.Dead = false
	r.QuestLevel = 0
	r.DungeonLevel = 1
	r.MaxDungeonLevel = 1
	r.Quest = nil
	r.Character.QuestStatus = "inactive"
	r.Store = []string{randArmorZero(), randWeaponZero()}
}

func (r *RPG) Destination(goto_ string) { r.Whereareyou = goto_ }

// CheckBacktrack: 50% at Mind==level; asymptotic 1/6..5/6.
func (r *RPG) CheckBacktrack() bool {
	differential := r.Character.Stats[4] - r.DungeonLevel
	var cutoff float64
	if differential < 0 {
		cutoff = float64(3-differential) / float64(6-6*differential)
	} else {
		cutoff = float64(3+5*differential) / float64(6+6*differential)
	}
	return RandFloat() < cutoff
}

func (r *RPG) InitQuest(level int) {
	q := NewQuest()
	q.GenQuest(level)
	r.Quest = q
}

// AddShopItem adds a random treasure item to the store.
func (r *RPG) AddShopItem() {
	shopItems := PQTreasuregen(r.Character.Level[1])
	candidates := []string{shopItems.Armor, shopItems.Weapon, shopItems.Ring}
	keys := []string{"armor", "weapon", "ring"}
	_ = keys
	for _, item := range candidates {
		if item != "" && !containsStr(r.Store, item) {
			r.Store = append(r.Store, item)
		}
	}
}

// Questhall handles quest assignment/completion.
func (r *RPG) Questhall() {
	c := r.Character
	if c.QuestStatus == "active" {
		msg := "As you enter the City-Hall, Mayor Percival looks at you expectantly. " +
			Ansi.Bold() + "'Did you collect the item and defeat the monster? No? Well, then, get back out there! I suggest you try Dungeon level " + strconv.Itoa(r.QuestLevel) + ".'" + Ansi.End()
		SendToConsole(WordWrap(msg, 70) + "\n")
		return
	}
	r.QuestLevel++
	r.InitQuest(r.QuestLevel)
	if c.QuestStatus == "inactive" {
		artifact0, artifact1 := "", ""
		if len(r.Quest.Artifact) > 0 {
			artifact0 = r.Quest.Artifact[0]
		}
		if len(r.Quest.Artifact) > 1 {
			artifact1 = strings.ToLower(r.Quest.Artifact[1])
		}
		msg1 := "In the City-Hall, Mayor Percival frets behind his desk. " + Ansi.Bold() + "'" + c.Name[1] + "! Just the person I was looking for. There's... something I need you to do. See, there are rumors of a horrible creature, called " + r.Quest.Name + ", roaming the dungeon. " + r.Quest.Description + " This monstrosity draws its power from " + artifact0 + ", " + artifact1 + " I need you to go into the dungeon, kill that beast, and bring back the artifact so my advisors can destroy it. The townspeople will be very grateful, and you'll receive a substantial reward! Now, get out of here and let me finish my paperwork.'" + Ansi.End()
		SendToConsole(WordWrap(msg1, 70) + "\n")
	} else if c.QuestStatus == "complete" {
		SendToConsole("Mayor Percival looks up excitedly. " + Ansi.Bold() + "'You have it! Well, thank my lucky stars. You're a True Hero, " + c.Name[1] + "!'" + Ansi.End() + "\n")
		exp := 5 * (r.QuestLevel - 1)
		gold := int(RandFloat()*2+1) * exp
		SendToConsole("You gain " + strconv.Itoa(exp) + " experience and " + strconv.Itoa(gold) + " gp!\n")
		c.CompleteQuest(exp, gold)
		if c.Level[0] >= c.Level[1]*10 {
			c.LevelUp()
		}
		r.AddShopItem()
		artifact0, artifact1 := "", ""
		if len(r.Quest.Artifact) > 0 {
			artifact0 = r.Quest.Artifact[0]
		}
		if len(r.Quest.Artifact) > 1 {
			artifact1 = r.Quest.Artifact[1]
		}
		msg1 := "Percival clears his throat hesitantly. " + Ansi.Bold() + "'Since I have you here, there... have been rumors of another problem in the dungeon. "
		msg2 := r.Quest.Name + " is its name. " + r.Quest.Description
		msg3 := " The source of its power is " + artifact0 + ", " + artifact1 + " Will you take this quest, same terms as last time (adjusting for inflation)? Yes? Wonderful! Now get out.'" + Ansi.End()
		SendToConsole(WordWrap(msg1+msg2+msg3, 70) + "\n")
	}
	c.QuestStatus = "active"
}

// GoDownstairs heads to the next lower dungeon level.
func (r *RPG) GoDownstairs() {
	r.Whereareyou = "start"
	r.DungeonLevel++
	if r.DungeonLevel > r.MaxDungeonLevel {
		r.MaxDungeonLevel = r.DungeonLevel
		r.AddShopItem()
	}
	SendToConsole("You head down the stairs to level " + strconv.Itoa(r.DungeonLevel) + "\n")
}

// Explore explores the dungeon (random room events).
func (r *RPG) Explore() {
	room := Choice6(1, 20)
	r.Whereareyou = "dungeon"
	c := r.Character
	switch {
	case room <= 2: // stairs
		SendToConsole("You find a flight of stairs, leading down! " + Ansi.Bold() + "Go down, or Stay?" + Ansi.End() + "\n")
		choice := ChooseFromList("Stairs> ", []string{"down", "go down", "stay"}, false, c, []string{"sheet", "help", "equip"})
		if choice != "stay" {
			r.GoDownstairs()
		} else {
			SendToConsole("You decide to stick around on level " + strconv.Itoa(r.DungeonLevel) + " a little while longer.\n")
		}
	case room <= 5: // chest
		msg := Ansi.Bold() + "You found a chest! " + Ansi.End()
		chest := PQTreasuregen(r.DungeonLevel)
		cl := LootBag{"gp": chest.GP, "armor": chest.Armor, "weapon": chest.Weapon, "ring": chest.Ring}
		c.DefeatEnemy(0, cl)
		var loot []string
		keys := []string{"armor", "weapon", "ring", "gp"}
		sort.Strings(keys)
		if chest.GP != 0 {
			loot = append(loot, strconv.Itoa(chest.GP)+" gp")
		}
		if chest.Armor != "" {
			loot = append(loot, "a "+chest.Armor)
		}
		if chest.Weapon != "" {
			loot = append(loot, "a "+chest.Weapon)
		}
		if chest.Ring != "" {
			loot = append(loot, "a Ring of "+chest.Ring)
		}
		if len(loot) == 0 {
			msg += "Sadly, it was empty."
		} else {
			msg += Ansi.Bold() + "Inside, you find " + strings.Join(loot, ", ") + "." + Ansi.End()
		}
		SendToConsole(msg + "\n")
	case room <= 8: // empty room + sandwich
		msg := "The room echoes with a hollow emptiness, and you reflect on the vagaries of living life alone... Then you eat" + sandgenString() + ", and get ready to kill more things."
		SendToConsole(WordWrap(msg, 70) + "\nYou regain " + strconv.Itoa(r.DungeonLevel) + " hp and sp!\n")
		c.Sammich(r.DungeonLevel)
	case room <= 10: // puzzle
		r.Whereareyou = "puzzle"
		p := NewPuzzle(r.DungeonLevel, c)
		r.Puzzle = p
		p.PuzzleInit()
	default: // combat
		msg := "You've stumbled on an enemy! It seems to be... "
		questcheck := r.MaxDungeonLevel - r.QuestLevel
		cutoff := float64(1+questcheck) / float64(10+2*questcheck)
		var combat *Combat
		if r.DungeonLevel == r.QuestLevel && r.Quest != nil && c.QuestStatus == "active" && RandFloat() < cutoff {
			combat = NewCombat(r.DungeonLevel, c, &r.Quest.Enemy)
			msg += Ansi.Bold() + r.Quest.Name + Ansi.End() + "!"
		} else {
			combat = NewCombat(r.DungeonLevel, c, nil)
			if r.DungeonLevel >= 10 {
				msg += Ansi.Red() + combat.Enemy.Name + Ansi.End() + "!"
			} else {
				msg += "a " + Ansi.Bold() + combat.Enemy.Name + Ansi.End() + "!"
			}
		}
		if combat.TurnOrder[0] == "player" {
			msg += " You get the jump on it."
		} else {
			msg += " It gets the jump on you."
		}
		SendToConsole(msg + "\n")
		r.Whereareyou = "combat"
		combat.AdvanceTurn()
		r.Combat = nil
	}
}

// ---- shop ----

func DisplayItemList(itemlist []string, sell bool) []string {
	unique := CollapseStringList(itemlist, true, false)
	withCounts := CollapseStringList(itemlist, true, true)
	var items []string
	ringNames := ringKeysLower()
	for j, i := range unique {
		price := PQItemWorth(i)
		if sell {
			price = price / 2
			if price < 1 {
				price = 1
			}
		}
		label := withCounts[j]
		if containsLower(ringNames, strings.ToLower(i)) {
			items = append(items, strconv.Itoa(j+1)+". Ring of "+label+" ("+strconv.Itoa(price)+")")
		} else {
			items = append(items, strconv.Itoa(j+1)+". "+label+" ("+strconv.Itoa(price)+")")
		}
	}
	return items
}

func ringKeysLower() []string {
	ks := ringKeys()
	for i := range ks {
		ks[i] = strings.ToLower(ks[i])
	}
	return ks
}

func containsLower(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func countIn(list []string, x string) int {
	n := 0
	for _, v := range list {
		if v == x {
			n++
		}
	}
	return n
}

func (r *RPG) VisitShop() {
	SendToConsole("The shopkeep greets you cheerfully. 'Welcome, hero! What can I do for you?'\n")
	r.Transactions()
}

func (r *RPG) Transactions() {
	c := r.Character
	msg1 := "His current inventory is: "
	inventory := DisplayItemList(r.Store, false)
	inventoryBasic := CollapseStringList(r.Store, true, false)
	if len(inventory) == 0 {
		msg1 += "Nothing!"
	} else {
		msg1 += strings.Join(inventory, " ") + "."
	}
	SendToConsole(WordWrap(msg1, 70) + "\n")
	msg2 := "Your current loot bag contains " + strconv.Itoa(c.Loot.GP) + " gp, and: "
	lootbag := DisplayItemList(c.Loot.Items, true)
	lootbagBasic := CollapseStringList(c.Loot.Items, true, false)
	if len(lootbag) == 0 {
		msg2 += "Nothing!"
	} else {
		msg2 += strings.Join(lootbag, " ") + "."
	}
	SendToConsole(WordWrap(msg2, 70) + "\n")
	SendToConsole("Buy Item# [Amount], Sell Item# [Amount], or Leave.\n")

	var buylist []string
	for i := 1; i <= len(inventory); i++ {
		item := inventoryBasic[i-1]
		for j := 1; j <= countIn(r.Store, item); j++ {
			buylist = append(buylist, strings.Join([]string{"buy", strconv.Itoa(i), strconv.Itoa(j)}, " "))
		}
		buylist = append(buylist, "buy "+strconv.Itoa(i))
	}
	var sellist []string
	for i := 1; i <= len(lootbag); i++ {
		item := lootbagBasic[i-1]
		for j := 1; j <= countIn(c.Loot.Items, item); j++ {
			sellist = append(sellist, strings.Join([]string{"sell", strconv.Itoa(i), strconv.Itoa(j)}, " "))
		}
		sellist = append(sellist, "sell "+strconv.Itoa(i))
	}
	options := append(append(buylist, sellist...), "leave")
	choice := ChooseFromList("Shop> ", options, false, c, []string{"sheet", "help"})
	if choice == "leave" {
		SendToConsole("You leave the shop and head back into the town square.\n\n")
		return
	}
	parts := strings.Fields(choice)
	worth := 0
	item := ""
	if len(parts) >= 2 {
		if idx, err := strconv.Atoi(parts[1]); err == nil {
			if parts[0] == "buy" {
				if idx-1 >= 0 && idx-1 < len(inventoryBasic) {
					item = inventoryBasic[idx-1]
				}
			} else {
				if idx-1 >= 0 && idx-1 < len(lootbagBasic) {
					item = lootbagBasic[idx-1]
				}
			}
			worth = PQItemWorth(item)
		}
	}
	count := 1
	if len(parts) >= 3 {
		if n, err := strconv.Atoi(parts[2]); err == nil {
			count = n
		} else {
			count = 1
		}
	}
	if worth == 0 {
		SendToConsole("I'm sorry, I don't know what that item is. Can you try again?\n")
	} else if len(parts) >= 1 && parts[0] == "buy" {
		if worth > c.Loot.GP {
			SendToConsole("You don't have enough gold to buy that, cheapskate!\n")
		} else {
			pl := ""
			if count != 1 {
				pl = "s"
			}
			SendToConsole("You buy " + strconv.Itoa(count) + " " + item + pl + "!\n")
			for i := 0; i < count; i++ {
				c.BuyLoot(item, worth)
				r.Store = removeStr(r.Store, item)
			}
		}
	} else if len(parts) >= 1 && parts[0] == "sell" {
		pl := ""
		if count != 1 {
			pl = "s"
		}
		SendToConsole("You sell " + strconv.Itoa(count) + " " + item + pl + "!\n")
		c.SellLoot(item, count)
	}
	r.Transactions()
}

// ---- shrine ----

func (r *RPG) VisitShrine() {
	c := r.Character
	gods := Godgen(2)
	r.Gods[0], r.Gods[1] = gods[0], gods[1]
	msg := "The Temple is mostly deserted at this time of day. Two of the altars catch your eye: one (choice 1) to " + r.Gods[0] + ", which offers Enlightenment on a sliding tithe scale; and one (choice 2) to " + r.Gods[1] + ", which promises Materialism for a single lump sum of 30,000gp."
	SendToConsole(WordWrap(msg, 70) + "\nOptions: Choice# Offering, or Leave\n")
	prompt := func() string {
		return GetUserInput("Temple> ", c, []string{"leave", "sheet", "equip", "help"})
	}
	choice := strings.ToLower(prompt())
	for choice != "leave" {
		parts := strings.Fields(choice)
		if len(parts) < 2 || (parts[0] != "1" && parts[0] != "2") {
			SendToConsole("You need to pick both an altar number (1 or 2) and an offering amount.\n")
			choice = strings.ToLower(prompt())
			continue
		}
		offering, err := strconv.Atoi(parts[1])
		if err != nil {
			SendToConsole("You need to pick both an altar number (1 or 2) and an offering amount.\n")
			choice = strings.ToLower(prompt())
			continue
		}
		r.Offering(parts[0], offering)
		Save(r)
		choice = strings.ToLower(prompt())
	}
	SendToConsole("You leave the shrine and head back into the town square.\n\n")
}

func (r *RPG) Offering(choice string, amount int) {
	c := r.Character
	altarIdx := 0
	if choice == "2" {
		altarIdx = 1
	}
	if amount < 0 {
		SendToConsole(WordWrap("You can't take money out of the offering bowl, not without offending "+r.Gods[altarIdx]+", which you do NOT want to do.", 70) + "\n")
		return
	}
	if amount == 0 {
		SendToConsole("Nothing ventured, nothing gained.\n")
		return
	}
	if amount > c.Loot.GP {
		SendToConsole(WordWrap("You don't have enough gold for that, man. Go back to the dungeon and make some scratch! (Or at least, put less in the offering bowl.)", 70) + "\n")
		return
	}
	if choice == "1" {
		r.ShrineGP += amount
		newexp := int((1.0 + math.Sqrt(1.0+8.0*float64(r.ShrineGP))) / 4.0)
		netexp := newexp - r.ShrineXP
		r.ShrineXP = newexp
		msg := "The bounds of your mind are expanded by a moment of attention from " + r.Gods[0] + "; this may not actually be a good thing, but at least you gain " + strconv.Itoa(netexp) + " experience."
		SendToConsole(WordWrap(msg, 70) + "\n")
		c.DefeatEnemy(netexp, LootBag{"gp": -amount})
		if c.Level[0] >= c.Level[1]*10 {
			c.LevelUp()
		}
		return
	}
	if choice == "2" {
		if amount < 30000 {
			SendToConsole(WordWrap("Nothing happens except for a feeling of insufficient funds... you scoop the gold back out of the offering bowl before anyone sees you, cheapskate.", 70) + "\n")
			return
		}
		typechoice := Choice6(0, 2)
		types := []string{"ring", "rarmor", "rweapon"}
		typesa := []string{"ring", "armor", "weapon"}
		type1 := types[typechoice]
		type1a := typesa[typechoice]
		var riches string
		if type1 == "ring" {
			ringk := make([]string, 0, len(D.Magic.Ring))
			for k := range D.Magic.Ring {
				ringk = append(ringk, k)
			}
			riches = choiceStr6(ringk)
		} else {
			var gearMap map[string]map[string]string
			if type1 == "rarmor" {
				gearMap = D.Gear.RArmor
			} else {
				gearMap = D.Gear.RWeapon
			}
			magicMap := D.Magic.RArmor
			if type1 == "rweapon" {
				magicMap = D.Magic.RWeapon
			}
			type2 := choiceStr6(randKeysStr(gearMap))
			rating := Choice6(0, 8)
			if rating == 0 {
				riches = gearMap[type2]["0"]
			} else {
				magic := 0
				if rating < 8 {
					lo := rating - 5
					if lo < 0 {
						lo = 0
					}
					hi := rating
					if hi > 3 {
						hi = 3
					}
					magic = Choice6(lo, hi)
				} else {
					magic = 3
				}
				nonmagic := strconv.Itoa(rating - magic)
				riches = ""
				if magic != 0 {
					if mm, ok := magicMap[type2][strconv.Itoa(magic)]; ok {
						riches = mm + " "
					}
				}
				riches += gearMap[type2][nonmagic]
			}
		}
		bag := LootBag{"gp": -amount, type1a: riches}
		c.DefeatEnemy(0, bag)
		msg := "The gold disappears from the offering bowl"
		if amount > 30000 {
			msg += " (with a thank you very much for the extra donation)"
		}
		msg += ", and you discover a "
		if type1a == "ring" {
			msg += "Ring of "
		}
		msg += riches + " in your lootbag!"
		SendToConsole(WordWrap(msg, 70) + "\n")
	}
}
