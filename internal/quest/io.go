package quest

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ---- terminal I/O (pq_utilities.get_user_input / choose_from_list / confirm_quit / pq_help) ----

var stdinReader = bufio.NewReader(os.Stdin)

func readLine() string {
	line, err := stdinReader.ReadString('\n')
	if err != nil && line == "" {
		os.Exit(0) // EOF on stdin -> exit cleanly (original raises EOFError)
	}
	return strings.TrimRight(line, "\r\n")
}

// ConfirmQuit asks to confirm; exits on yes.
func ConfirmQuit() {
	SendToConsole("Remember that your last save was the last time you rested.\n")
	fmt.Print(Ansi.Bold() + "Are you sure you want to quit (y/n)? " + Ansi.End())
	choice := readLine()
	if containsStr([]string{"y", "yes", "quit"}, strings.ToLower(strings.TrimSpace(choice))) {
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

	fmt.Print(Ansi.Bold() + prompt + Ansi.End())
	userInput := readLine()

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
