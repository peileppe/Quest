package quest

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Color holds ANSI escape codes (colorama in the original; plain ANSI in Go).
type Color struct{}

var Ansi = Color{}

func (Color) Purple() string    { return "\033[95m" }
func (Color) Cyan() string      { return "\033[96m" }
func (Color) DarkCyan() string  { return "\033[36m" }
func (Color) Blue() string      { return "\033[94m" }
func (Color) Green() string     { return "\033[92m" }
func (Color) Yellow() string    { return "\033[93m" }
func (Color) Red() string       { return "\033[91m" }
func (Color) Bold() string      { return "\033[1m" }
func (Color) Underline() string { return "\033[4m" }
func (Color) End() string       { return "\033[0m" }

// SendToConsole prints all parts joined with no separator (original send_to_console).
func SendToConsole(parts ...string) { fmt.Print(strings.Join(parts, "")) }

// shared random source
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// Seed makes randomness deterministic (tests).
func Seed(n int64) { rng = rand.New(rand.NewSource(n)) }

// RandInt returns a uniformly random int in [a, b] inclusive (Python random.randint).
func RandInt(a, b int) int {
	if b <= a {
		return a
	}
	return a + rng.Intn(b-a+1)
}

// RandFloat returns [0.0, 1.0) (Python random.random).
func RandFloat() float64 { return rng.Float64() }

// Choice returns a uniformly random element, or zero value if empty.
func Choice[T any](s []T) T {
	var zero T
	if len(s) == 0 {
		return zero
	}
	return s[rng.Intn(len(s))]
}

// Sample returns k unique random elements (Python random.sample).
func Sample[T any](s []T, k int) []T {
	if k > len(s) {
		k = len(s)
	}
	cp := make([]T, len(s))
	copy(cp, s)
	rng.Shuffle(len(cp), func(i, j int) { cp[i], cp[j] = cp[j], cp[i] })
	return cp[:k]
}

// Choice6 returns one of 6 iid rolls — original random.choice([randint(a,b) for _ in range(6)]).
func Choice6(a, b int) int {
	rolls := make([]int, 6)
	for i := range rolls {
		rolls[i] = RandInt(a, b)
	}
	return Choice(rolls)
}

// Choice6Fn returns one of 6 iid picks produced by fn.
func Choice6Fn(fn func() int) int {
	rolls := make([]int, 6)
	for i := range rolls {
		rolls[i] = fn()
	}
	return Choice(rolls)
}

// AtkRoll ports pq_utilities.atk_roll. attack/defense are [lo, hi]; hi<=lo means flat base.
func AtkRoll(attack, defense [2]int, attackAdjust, defenseAdjust int) int {
	var atkResult int
	if attack[1] <= attack[0] {
		atkResult = attack[0] + attackAdjust
	} else {
		atkResult = Choice6(attack[0], attack[1]) + attackAdjust
	}
	var dfnResult int
	if defense[1] <= defense[0] {
		dfnResult = defense[0] + defenseAdjust
	} else {
		dfnResult = Choice6(defense[0], defense[1]) + defenseAdjust
	}
	return atkResult - dfnResult
}

// CollapseStringList removes duplicates preserving first-seen order; optional sort; optional " xN" counts.
func CollapseStringList(list []string, sortit, addcounts bool) []string {
	collapsed := make([]string, 0, len(list))
	for _, i := range list {
		found := false
		for _, c := range collapsed {
			if c == i {
				found = true
				break
			}
		}
		if !found {
			collapsed = append(collapsed, i)
		}
	}
	if sortit {
		sort.Strings(collapsed)
	}
	if !addcounts {
		return collapsed
	}
	out := make([]string, len(collapsed))
	for j, i := range collapsed {
		count := 0
		for _, x := range list {
			if x == i {
				count++
			}
		}
		tag := ""
		if count > 1 {
			tag = " x" + strconv.Itoa(count)
		}
		out[j] = i + tag
	}
	return out
}

// Capitalize upper-cases first rune, lower-cases the rest (Python str.capitalize).
func Capitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(strings.ToLower(s))
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// TitleCase capitalizes each word (item-name normalization).
func TitleCase(s string) string {
	parts := strings.Fields(s)
	for i := range parts {
		parts[i] = Capitalize(parts[i])
	}
	return strings.Join(parts, " ")
}

// WordWrap wraps text to width, greedy, like textwrap.fill.
func WordWrap(s string, width int) string {
	if width <= 0 {
		width = 70
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if len(line)+1+len(w) > width {
				out = append(out, line)
				line = w
			} else {
				line += " " + w
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
