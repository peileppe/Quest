package quest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// ---- saving (replaces Python shelve/pickle; versioned JSON, atomic write) ----

const SaveFormatVersion = 1

type SaveFile struct {
	Version int  `json:"version"`
	RPG     *RPG `json:"rpg"`
}

func safeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "anonymous"
	}
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == os.PathSeparator || r == 0 {
			return '_'
		}
		return r
	}, name)
	return name
}

// SaveDir returns (and creates) ./saves.
func SaveDir() string {
	dir := "saves"
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func savePath(player string) string { return filepath.Join(SaveDir(), safeName(player)+".json") }

// Save atomically writes rpg to a versioned JSON file.
func Save(r *RPG) error {
	sf := SaveFile{Version: SaveFormatVersion, RPG: r}
	b, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return err
	}
	tmp := savePath(r.PlayerName) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, savePath(r.PlayerName))
}

// Load reads a saved game; returns nil if none.
func Load(player string) *RPG {
	b, err := os.ReadFile(savePath(player))
	if err != nil {
		return nil
	}
	var sf SaveFile
	if err := json.Unmarshal(b, &sf); err != nil {
		return nil
	}
	if sf.RPG == nil {
		return nil
	}
	r := sf.RPG
	if r.Character == nil {
		r.Character = NewCharacter(r)
	}
	r.Character.RPG = r
	// legacy saves may have a generated name[0]; your name is name[1].
	if r.Character.Name[1] != "" {
		r.Character.Name[0] = r.Character.Name[1]
	}
	if r.Character.Loot.Items == nil {
		r.Character.Loot.Items = []string{}
	}
	if r.Character.Temp.Stats == nil {
		r.Character.Temp = NewTemp()
	}
	if r.Store == nil {
		r.Store = []string{}
	}
	return r
}

// ListSaves returns sorted player names with saves.
func ListSaves() []string {
	entries, err := os.ReadDir(SaveDir())
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") {
			names = append(names, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	sortStrings(names)
	return names
}

// RenameSave renames a saved player (pq_save.writeSave; fixed db[oldName]->db[key]).
func RenameSave(oldName, newName string) error {
	r := Load(oldName)
	if r == nil {
		return os.ErrNotExist
	}
	old := savePath(oldName)
	r.PlayerName = newName
	if r.Character != nil {
		r.Character.Name[1] = newName
	}
	if err := Save(r); err != nil {
		return err
	}
	if old != savePath(newName) {
		return os.Remove(old)
	}
	return nil
}
