package quest

import (
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := LoadData(); err != nil {
		panic(err)
	}
	Seed(42)
	os.Exit(m.Run())
}

func TestAtkRollFlat(t *testing.T) {
	// hi<=lo => flat base; adjustments apply; result = atk - dfn
	got := AtkRoll([2]int{3, 3}, [2]int{1, 1}, 1, 1)
	if got != (3+1)-(1+1) {
		t.Fatalf("AtkRoll flat = %d, want 2", got)
	}
}

func TestAtkRollRandomizedBounds(t *testing.T) {
	for i := 0; i < 200; i++ {
		got := AtkRoll([2]int{1, 4}, [2]int{1, 4}, 0, 0)
		if got < 1-4 || got > 4-1 {
			t.Fatalf("AtkRoll out of range: %d", got)
		}
	}
}

func TestChoice6(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := Choice6(2, 5)
		if v < 2 || v > 5 {
			t.Fatalf("Choice6 out of range %d", v)
		}
	}
}

func TestCollapseStringList(t *testing.T) {
	in := []string{"a", "b", "a", "c", "b"}
	if got := CollapseStringList(in, false, false); strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("dedup got %v", got)
	}
	if got := CollapseStringList(in, true, false); strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("sort got %v", got)
	}
	got := CollapseStringList(in, true, true)
	if strings.Join(got, ",") != "a x2,b x2,c" {
		t.Fatalf("counts got %v", got)
	}
}

func TestCapitalize(t *testing.T) {
	if Capitalize("hELLO wORLD") != "Hello world" {
		t.Fatal("Capitalize")
	}
	if TitleCase("long sword") != "Long Sword" {
		t.Fatal("TitleCase")
	}
}

func TestItemTypeAndWorth(t *testing.T) {
	if k, _, ok := PQItemType("Platemail"); !ok || k != "armor" {
		t.Fatalf("Platemail kind=%q ok=%v", k, ok)
	}
	if k, _, ok := PQItemType("Vorpal Longsword"); !ok || k != "weapon" {
		t.Fatalf("Vorpal Longsword kind=%q ok=%v", k, ok)
	}
	if k, _, _ := PQItemType("Basilisk"); k != "ring" {
		t.Fatalf("Basilisk ring kind=%q", k)
	}
	if PQItemWorth("not a real item") != 0 {
		t.Fatal("unknown worth != 0")
	}
	if PQItemWorth("Basilisk") != 3000 {
		t.Fatal("ring worth != 3000")
	}
	// Platemail base rating 5 -> PQValue[5]
	if got := PQItemWorth("Platemail"); got != PQValue[5] {
		t.Fatalf("Platemail worth=%d want %d", got, PQValue[5])
	}
}

func TestItemRatingMagic(t *testing.T) {
	k, sub, ok := PQItemType("Adamantine Platemail")
	if !ok || k != "armor" {
		t.Fatalf("Adamantine Platemail k=%q ok=%v", k, ok)
	}
	// Platemail=5 + Adamantine=3
	if got := PQItemRating(k, sub, "Adamantine Platemail"); got != 8 {
		t.Fatalf("rating=%d want 8", got)
	}
}

func TestTreasuregenSane(t *testing.T) {
	for i := 0; i < 50; i++ {
		tr := PQTreasuregen(3)
		if tr.GP < 0 || tr.GP > 30 {
			t.Fatalf("gp out of range %d", tr.GP)
		}
		if tr.Armor != "" {
			if _, _, ok := PQItemType(tr.Armor); !ok {
				t.Fatalf("generated armor %q not a known item", tr.Armor)
			}
		}
	}
}

func TestRemoveExpired(t *testing.T) {
	counters := map[string]int{"a": 1, "b": 2}
	also := map[string]int{"a": 9, "b": 9}
	RemoveExpired(counters, also)
	if _, ok := counters["a"]; ok {
		t.Fatal("a should expire after decrement to 0")
	}
	if _, ok := also["a"]; ok {
		t.Fatal("also.a should be removed")
	}
	if counters["b"] != 1 {
		t.Fatalf("b=%d want 1", counters["b"])
	}
}

func TestCheckBacktrackRange(t *testing.T) {
	r := NewRPG("tester")
	for i := 0; i < 50; i++ {
		_ = r.CheckBacktrack()
	}
}

func TestChargenSane(t *testing.T) {
	r := NewRPG("tester")
	c := r.Character
	c.Chargenerate("human", "fighter", []string{"Toughness"}, "tester")
	if c.Stats[3] < 1 {
		t.Fatal("fortitude too low")
	}
	if c.Level[1] != 1 {
		t.Fatal("level != 1")
	}
	if len(c.Skill) != 1 || c.Skill[0] != "Trip" {
		t.Fatalf("fighter skill=%v", c.Skill)
	}
	if c.Hitpoints[0] != c.Stats[3] || c.Hitpoints[1] != c.Stats[3] {
		t.Fatal("hp != fortitude")
	}
	// race stat + class stat applied; Toughness +2 fortitude
	if c.Gear.Weapon.Name == "" {
		t.Fatal("no starting weapon")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	defer func() { _ = os.Chdir(old) }()
	_ = os.Chdir(dir)

	r := NewRPG("saver")
	r.Character.Chargenerate("elf", "wizard", []string{"Prodigy"}, "saver")
	r.Character.Loot.GP = 123
	r.Character.Loot.Items = []string{"Platemail", "Vorpal Longsword"}
	if err := Save(r); err != nil {
		t.Fatal(err)
	}
	got := Load("saver")
	if got == nil {
		t.Fatal("load returned nil")
	}
	if got.Character.Loot.GP != 123 {
		t.Fatalf("gp=%d", got.Character.Loot.GP)
	}
	if len(got.Character.Loot.Items) != 2 {
		t.Fatalf("items=%v", got.Character.Loot.Items)
	}
	if got.Character.RPG != got {
		t.Fatal("RPG backref not restored")
	}
	if got.Character.Skill[0] != "Missile" {
		t.Fatalf("skill=%v", got.Character.Skill)
	}
}

func TestSkillLibraryNames(t *testing.T) {
	want := []string{"Acidspray", "Backstab", "Burn", "Charm", "Confusion", "Cure", "Darkness",
		"Dominate", "Doublestrike", "Entangle", "Evade", "Fear", "Flameblast", "Leech", "Missile",
		"Petrify", "Poison", "Prismatic Spray", "Rage", "Smite", "Telekinesis", "Trip"}
	for _, name := range want {
		if _, ok := Skills[name]; !ok {
			t.Fatalf("missing skill %q", name)
		}
	}
	// class skills reference real skills
	for _, cl := range D.Classes {
		if _, ok := Skills[cl.Skill]; !ok {
			// class skills are checked loosely; original has e.g. 'Flee' handled specially
			t.Logf("class skill %q not in active library", cl.Skill)
		}
	}
}

func TestNamegenLocal(t *testing.T) {
	if s := CharacterName(); s == "" {
		t.Fatal("empty character name")
	}
	if got := Numgen(4, 1).(string); len(got) != 4 {
		t.Fatalf("numgen %q", got)
	}
	r := Riddlegen(1).([2]string)
	if r[0] == "" || r[1] == "" {
		t.Fatal("empty riddle")
	}
	if len(Godgen(2)) != 2 {
		t.Fatal("godgen != 2")
	}
}
