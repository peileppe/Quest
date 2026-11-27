package quest

import (
	"io"
	"os"
	"sort"
	"strings"

	"github.com/chzyer/readline"
)

// ---- terminal I/O (pq_utilities.get_user_input / choose_from_list / confirm_quit / pq_help) ----
//
// Line editing + history via github.com/chzyer/readline (the original used
// Python's `readline`): LEFT/RIGHT edit, UP/DOWN recall command history,
// Home/End/Ctrl-A/Ctrl-E/Ctrl-K/Ctrl-W/Ctrl-U, TAB completion, persistent
// history file. (Original Python `readline` gave up/down history + left/right
// editing + TAB; my earlier bufio reader passed arrow-key escapes through.)

var rl *readline.Instance

func historyFilePath() string {
	dir := SaveDir()
	return dir + "/.quest_history"
}

func ensureRL() {
	if rl != nil {
		return
	}
	rl, _ = readline.NewEx(&readline.Config{
		Prompt:            "",
		HistoryFile:       historyFilePath(),
		HistoryLimit:      1000,
		HistorySearchFold: true,
	})
	if rl == nil {
		rl, _ = readline.New("")
	}
}

// CloseInput closes the readline instance (persist history).
func CloseInput() {
	if rl != nil {
		_ = rl.Close()
		rl = nil
	}
}

// prefixCompleter restores original PQ_Completer TAB completion against options.
type prefixCompleter struct{ options []string }

func (c prefixCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	if pos <= 0 {
		return
	}
	start := pos
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	word := string(line[start:pos])
	for _, o := range c.options {
		if strings.HasPrefix(strings.ToLower(o), strings.ToLower(word)) {
			newLine = append(newLine, []rune(o[len(word):]))
		}
	}
	length = len(word)
	return
}

func readLineEditing(prompt string, completionOptions []string) string {
	ensureRL()
	rl.SetPrompt(prompt)
	if completionOptions != nil && rl.Config != nil {
		rl.Config.AutoComplete = prefixCompleter{options: completionOptions}
	}
	line, err := rl.Readline()
	if err == io.EOF {
		SendToConsole("\n")
		CloseInput()
		os.Exit(0) // EOF on stdin -> exit cleanly (original raises EOFError)
	}
	if err == readline.ErrInterrupt { // Ctrl-C
		return ""
	}
	if err != nil {
		return ""
	}
	return strings.TrimRight(line, "\r\n")
}

// ConfirmQuit asks to confirm; exits on yes.
func ConfirmQuit() {
	SendToConsole("Remember that your last save was the last time you rested.\n")
	choice := readLineEditing(Ansi.Bold()+"Are you sure you want to quit (y/n)? "+Ansi.End(), nil)
	if containsStr([]string{"y", "yes", "quit"}, strings.ToLower(strings.TrimSpace(choice))) {
		CloseInput()
		os.Exit(0)
	}
}

// GetUserInput reads a line, handling sheet/help/equip/quit.
func GetUserInput(prompt string, character *Character, options []string) string {
	opts := append([]string{}, options...)
	if !containsStrFold(opts, "Quit") {
		opts = append(opts, "Quit")
	}
	lowered := make([]string, len(opts))
	for i, o := range opts {
		lowered[i] = strings.ToLower(o)
	}

	// completion candidates (original PQ_Completer): options + always-allowed + sheet/equip
	completion := append(append([]string{}, opts...), "sheet", "equip", "help")
	userInput := readLineEditing(Ansi.Bold()+prompt+Ansi.End(), completion)

	has := func(name string) bool { return containsStr(lowered, name) }
	li := strings.ToLower(strings.TrimSpace(userInput))

	if has("sheet") && character != nil && li == "sheet" {
		character.TellChar()
		return GetUserInput(prompt, character, opts)
	}
	if has("help") && li == "help" {
		PQHelp()
		return GetUserInput(prompt, character, opts)
	}
	if has("equip") && character != nil && li == "equip" {
		character.Equip()
		return GetUserInput(prompt, character, opts)
	}
	if li == "quit" {
		ConfirmQuit()
		return GetUserInput(prompt, character, opts)
	}
	return userInput
}

func containsStrFold(s []string, x string) bool {
	for _, v := range s {
		if strings.EqualFold(v, x) {
			return true
		}
	}
	return false
}

// ChooseFromList accepts input matching one option (case-insensitive); rand allows "random".
func ChooseFromList(prompt string, options []string, rand bool, character *Character, allowed []string) string {
	if allowed == nil {
		allowed = []string{"Help"}
	}
	choice := GetUserInput(prompt, character, append(append([]string{}, options...), allowed...))
	for !containsFold(options, choice) {
		if rand && strings.EqualFold(strings.TrimSpace(choice), "random") {
			return Choice(options)
		}
		SendToConsole("Sorry, I didn't understand your choice. Try again?\n")
		choice = GetUserInput(prompt, character, append(append([]string{}, options...), allowed...))
	}
	for _, o := range options {
		if strings.EqualFold(o, strings.TrimSpace(choice)) {
			return o
		}
	}
	return choice
}

func containsFold(s []string, x string) bool {
	for _, v := range s {
		if strings.EqualFold(v, strings.TrimSpace(x)) {
			return true
		}
	}
	return false
}

// PQHelp opens the help library.
func PQHelp() {
	helpTopics := D.HelpStrings
	names := make([]string, 0, len(helpTopics))
	for k := range helpTopics {
		names = append(names, k)
	}
	sort.Strings(names)
	SendToConsole(WordWrap("Help topics: "+strings.Join(names, ", ")+"; Exit to return to game.", 70) + "\n")
	options := append(append([]string{}, names...), "Exit")
	topic := ChooseFromList("Help> ", options, false, nil, []string{})
	for topic != "Exit" {
		SendToConsole(Ansi.Bold() + "TOPIC: " + strings.ToUpper(topic) + Ansi.End() + "\n")
		if topic != "Armor" && topic != "Weapons" && topic != "Races" && topic != "Classes" && topic != "Feats" {
			SendToConsole(WordWrap(helpTopics[topic], 70) + "\n")
		} else {
			SendToConsole(helpTopics[topic] + "\n")
		}
		topic = ChooseFromList("Help> ", options, false, nil, []string{})
	}
}
