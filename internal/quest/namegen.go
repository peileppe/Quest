package quest

import (
	"strconv"
	"strings"
)

// ---- name & flavor generators (pq_namegen.py) ----

var sandwichAdjectives = []string{
	" a beautiful", " a delicious", " an elegant", " a fantastic", " a mesmerizing",
	" an enchanting", " an amazing", " a fabulous", " a deadly", " an adventurous",
	" an ambitious", " a brave", " a creative", " a discreet", " an exuberant",
	" a faithful", " a friendly", " a gentle", " a damn good", " an imaginative",
	" an intellectual", " a loving", " a loyal", "a modest", " a neat", " an optimistic",
	" a jovial", " a kick-ass", " a healthy", " a passionate", " a pioneering",
	" a plucky", " a philosophical", " a quirky", " a reliable", " a sincere",
	" a thoughtful", " a terrific", " an understated", " a vivacious", " a wonderful",
	" a xenophilic", " a youthful", " a zany",
}

var sandwichToppings = []string{
	"avocado", "lettuce", "tomato", "mozzarella cheese", "bacon", "spam", "peanut butter",
	"bratwurst", "cruelty-free PETA-approved fake guinea-pig", "digital", "cucumber", "tofu",
	"-if slightly burnt-", "recursive", "banana", "ice-cream", "ham&jam", "tuna", "double cheese",
	"olive", "..erm.. just", "self-made", "generic", "sand", "witch", "two-hander",
}

// Sandgen generates a random sandwich (n=1 returns a string, else []string).
func Sandgen(n ...int) any {
	k := 1
	if len(n) > 0 {
		k = n[0]
	}
	such := Sample(sandwichAdjectives, k)
	topping := Sample(sandwichToppings, k)
	out := make([]string, k)
	for i := 0; i < k; i++ {
		out[i] = such[i] + " " + topping[i] + " sandwich"
	}
	if k == 1 {
		return out[0]
	}
	return out
}

func sandgenString() string {
	if s, ok := Sandgen(1).(string); ok {
		return s
	}
	return " a sandwich"
}

// scrabble weighted letter tables
type weighted struct {
	letter string
	weight int
}

var consonants = []weighted{
	{"b", 2}, {"c", 2}, {"ch", 1}, {"d", 4}, {"f", 2}, {"g", 3}, {"h", 2}, {"j", 1},
	{"k", 1}, {"l", 4}, {"m", 2}, {"n", 6}, {"p", 2}, {"q", 1}, {"qu", 1}, {"r", 6},
	{"s", 4}, {"t", 6}, {"v", 2}, {"w", 2}, {"x", 1}, {"z", 1},
}
var vowels = []weighted{{"a", 9}, {"e", 12}, {"i", 9}, {"o", 8}, {"u", 4}, {"y", 2}}

func selection(table []weighted) string {
	s := 0
	for _, w := range table {
		s += w.weight
	}
	n := RandInt(1, s) // randrange(s)+1
	for _, w := range table {
		n -= w.weight
		if n <= 0 {
			return w.letter
		}
	}
	return ""
}

// SimpleNamegen generates names using scrabble letter distribution (n=1 returns string, else []string).
func SimpleNamegen(minsyl, maxsyl, n int) any {
	var names []string
	for j := 0; j < n; j++ {
		numsyl := RandInt(minsyl, maxsyl)
		var word strings.Builder
		for i := 0; i < numsyl; i++ {
			flag := false
			if RandInt(0, 99) < 60 {
				word.WriteString(selection(consonants))
				flag = true
			}
			word.WriteString(selection(vowels))
			if !flag || RandInt(0, 99) < 40 {
				word.WriteString(selection(consonants))
			}
		}
		names = append(names, word.String())
	}
	if n == 1 {
		return names[0]
	}
	return names
}

// CharacterName replaces the original web_namegen (Py2 xmlrpclib->dicelog.com;
// the peileppe fork stubbed it to 'the young'). Local, no network.
func CharacterName() string {
	if s, ok := SimpleNamegen(5, 12, 1).(string); ok {
		return strings.ReplaceAll(s, "\n", " ")
	}
	return "the young"
}

var dragonname1 = []string{
	"Vi", "Ig", "R", "Ci", "Ni", "Ba", "Be", "Bi", "Bre", "Bry", "Ca", "Ce", "Che", "Ci",
	"Co", "Col", "Cu", "Da", "De", "Do", "Du", "Em", "Fe", "Fi", "Ga", "Gi", "He", "He",
	"Ho", "In", "Ir", "Ith", "Je", "Ji", "Ka", "Ke", "Ki", "Ko", "Ky", "Le", "Li", "Lo",
	"Lu", "Ly", "Ma", "Me", "Mo", "Mi", "Mne", "My", "Na", "Ne", "No", "Pa", "Pe", "Po",
	"Que", "Qui", "Quo", "Ra", "Re", "Rho", "Ri", "Ro", "Ru", "Ry", "Sa", "Se", "Sha",
	"She", "Sho", "Shu", "Si", "So", "Ste", "Su", "Sy", "Tae", "Ta", "Te", "Ti", "To",
	"Tu", "Ty", "Va", "Ve", "Vo", "Ze", "Zi", "Ju", "Hi", "Fu", "Bri", "Oh", "Gre", "Gra",
	"Av", "Rha", "Um", "Hu", "Nv", "Ap", "As", "At", "Fa", "Fra", "Cor", "Cul", "Dal",
	"Dar", "Mer", "Mar",
}
var dragonname2 = []string{
	"ar", "al", "am", "ath", "an", "ad", "bi", "el", "en", "lu", "ta", "thy", "th", "ir",
	"il", "ith", "in", "re", "ri", "ro", "ra", "rth", "rro", "gh", "ga", "li", "lth", "lla",
	"la", "si", "sa", "lo", "vo", "na", "nth", "ni", "nnu", "no", "nno", "ne", "yo", "yd",
	"oth", "dre", "do", "de", "da", "du", "mma", "mro", "mi", "sso", "ssi", "zz", "ze",
	"vu", "nni", "ja", "us", "zo", "lle",
}

func choiceStr6(s []string) string {
	rolls := make([]string, 6)
	for i := range rolls {
		rolls[i] = Choice(s)
	}
	return Choice(rolls)
}

// DragonNamegen agglutinates syllables into a draconic name (n=1 returns string, else []string).
func DragonNamegen(minsyl, maxsyl, n int) any {
	var names []string
	for i := 0; i < n; i++ {
		var word strings.Builder
		word.WriteString(choiceStr6(dragonname1))
		numsyl := RandInt(minsyl, maxsyl)
		for j := 0; j < numsyl; j++ {
			word.WriteString(choiceStr6(dragonname2))
		}
		names = append(names, word.String())
	}
	if n == 1 {
		return names[0]
	}
	return names
}

// Artygen generates a powerful artifact "Name : description" (n=1 returns string, else []string).
func Artygen(n int) any {
	var artifact []string
	for k := 0; k < n; k++ {
		var pieces []string
		for _, list := range D.ArtifactDict {
			pieces = append(pieces, choiceStr6(list))
		}
		artifact = append(artifact, strings.Join(pieces, " "))
	}
	if n == 1 {
		return artifact[0]
	}
	return artifact
}

// MonsterGen generates a monster description (courtesy Swordgleam / ChaoticShiny).
func MonsterGen(n int) any {
	md := D.MonsterDescDict
	pick := func(key string) string { return Choice(md[key]) }
	var monster []string
	for kk := 0; kk < n; kk++ {
		sz := pick("size")
		typ := pick("type")
		th := pick("thing")
		lv := pick("lives")
		pl := pick("place")
		desc1 := "This " + strings.Join([]string{sz, typ, th, lv, "in", pl + "."}, " ")
		desc := desc1
		if RandInt(0, 1) == 1 {
			hw := pick("how")
			pt := "its prey, which includes"
			z := RandInt(1, 3)
			var chosen []string
			for i := 0; i < z; i++ {
				chosen = append(chosen, Choice(filterOutNotIn(md["prey"], chosen)))
			}
			chosen = append(chosen, Choice(filterOutNotIn(md["prey"], chosen)))
			pr := strings.Join(chosen, ", ")
			// insert "and" before last element
			if len(chosen) >= 2 {
				pr = strings.Join(chosen[:len(chosen)-1], ", ") + " and " + chosen[len(chosen)-1]
			}
			desc = strings.Join([]string{desc1, "It " + hw + " " + pt + " " + pr + "."}, " ")
		}
		pt := "It attacks with"
		matk := pick("mattack")
		z := 0
		if RandInt(0, 2) != 1 {
			z++
		}
		if RandInt(0, 5) == 1 {
			z++
		}
		atk := ""
		for i := 0; i < z; i++ {
			atk += Choice(filterOut(md["attack"], atk)) + ", "
		}
		atk += "and " + Choice(filterOut(md["attack"], atk))
		if !strings.HasPrefix(atk, "and") {
			matk += ", "
		}
		desc = strings.Join([]string{desc, pt, matk, atk + "."}, " ")
		if RandInt(0, 2) == 1 {
			desc = strings.Join([]string{desc, "It", pick("dis"), pick("weak") + "."}, " ")
		}
		if RandInt(0, 9) > 5 {
			hl := pick("hl")
			grp := ""
			if RandInt(0, 5) == 1 {
				grp = "alone"
			} else {
				r1 := RandInt(1, 5)
				r2 := RandInt(1, 20) + r1
				grp = strings.Join([]string{"in", pick("group"), "of", strconv.Itoa(r1) + "-" + strconv.Itoa(r2)}, " ")
			}
			desc = strings.Join([]string{desc, "They", hl, grp + "."}, " ")
		}
		if RandInt(0, 9) > 5 {
			desc = strings.Join([]string{desc, pick("rumor"), pick("rumor2") + "."}, " ")
		}
		monster = append(monster, desc)
	}
	if n == 1 {
		return monster[0]
	}
	return monster
}

func filterOutNotIn(list, chosen []string) []string {
	var out []string
	for _, x := range list {
		if !containsStr(chosen, x) {
			out = append(out, x)
		}
	}
	if len(out) == 0 {
		return list
	}
	return out
}

func filterOut(list []string, s string) []string {
	var out []string
	for _, x := range list {
		if !strings.Contains(s, x) {
			out = append(out, x)
		}
	}
	if len(out) == 0 {
		return list
	}
	return out
}

// Taverngen generates a random tavern name.
func Taverngen(n int, longname bool) any {
	tav := D.Taverns
	var tavern []string
	for kk := 0; kk < n; kk++ {
		pick := choiceStr6(tav[0])
		pick += choiceStr6(tav[1])
		if longname && len(tav) > 2 {
			pick += choiceStr6(tav[2])
		}
		tavern = append(tavern, pick)
	}
	if n == 1 {
		return tavern[0]
	}
	return tavern
}

// Riddlegen grabs a riddle; n=1 returns [2]string{answer,text}, else [][2]string.
func Riddlegen(n int) any {
	riddles := D.Riddles
	keys := make([]string, 0, len(riddles))
	for k := range riddles {
		keys = append(keys, k)
	}
	var riddle [][2]string
	for i := 0; i < n; i++ {
		answer := choiceStr6(keys)
		riddle = append(riddle, [2]string{answer, riddles[answer]})
	}
	if n == 1 {
		return riddle[0]
	}
	return riddle
}

// Numgen produces a random string of l digits (n=1 returns string, else []string).
func Numgen(l, n int) any {
	var number []string
	for i := 0; i < n; i++ {
		answer := ""
		for j := 0; j < l; j++ {
			answer += strconv.Itoa(RandInt(0, 9))
		}
		number = append(number, answer)
	}
	if n == 1 {
		return number[0]
	}
	return number
}

// Godgen grabs random Lovecraft deities (random.choice([random.sample(gods,n) x6])).
func Godgen(n int) []string {
	gods := D.Gods
	rolls := make([][]string, 6)
	for i := range rolls {
		rolls[i] = Sample(gods, n)
	}
	return Choice(rolls)
}
