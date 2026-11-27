// Package data embeds the original game's JSON data files verbatim.
package data

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed *.json
var FS embed.FS

func Load(name string, v any) error {
	b, err := FS.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func MustLoad(name string, v any) {
	if err := Load(name, v); err != nil {
		panic(err)
	}
}
