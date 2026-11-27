package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"quest/internal/quest"
)

func main() {
	if err := quest.LoadData(); err != nil {
		fmt.Fprintln(os.Stderr, "failed to load game data:", err)
		os.Exit(1)
	}
	quest.Seed(time.Now().UnixNano())

	quest.SendToConsole(quest.QuestBanner + "\n")
	quest.SendToConsole(quest.WordWrap("Welcome to Quest! This is a solo random dungeoncrawl rpg rewritten in Go (originally Percival's Quest by sirpercival).", 70) + "\n")

	playerName := quest.GetUserInput("Please enter your player name> ", nil, nil)
	if strings.TrimSpace(playerName) == "" {
		playerName = "anonymous"
	}

	msg := "Welcome, " + playerName + "!"
	rpg := quest.NewRPG(playerName)
	newgame := false

	if temp := quest.Load(playerName); temp != nil {
		msg += " You currently have a game saved. Would you like to load it?"
		quest.SendToConsole(msg + "\n")
		loadit := quest.GetUserInput("Load (y/n)> ", nil, []string{"Yes", "No", "Y", "N", "Load"})
		if contains([]string{"y", "yes", "load"}, strings.ToLower(strings.TrimSpace(loadit))) {
			rpg = temp
			quest.SendToConsole("Game successfully loaded.\n")
			rpg.Character.TellChar()
		} else {
			newgame = true
		}
	} else {
		quest.SendToConsole(msg + " You don't have a character saved...\n")
		newgame = true
	}

	if newgame {
		rpg = generate(rpg)
	}

	msg = "You begin in the town square. \n"
	msg += "(Please note that at almost any prompt, you can choose Sheet to look at your charsheet, Equip to change your equipment, Help to enter the help library, or Quit to quit.)"
	quest.SendToConsole(quest.WordWrap(msg, 70) + "\n")
	msg = "To the East is your humble abode and warm bed; to the North, the General Store where various and sundry goods may be purchased; to the West, the City-Hall where the mayor makes his office; to the Northwest, the local Temple to the Unknowable Gods; and to the South lie the gates of the city, leading out to the Dungeon."
	quest.SendToConsole(quest.WordWrap(msg, 70) + "\n")

	town(rpg)
}

func contains(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func town(rpg *quest.RPG) {
	for {
		if rpg.Character.Dead {
			quest.SendToConsole("You are dead!\n")
			deadchar(rpg)
			return
		}
		quest.SendToConsole("Where would you like to go?\n" + quest.Ansi.Bold() + "Options: Home, City-Hall, Bazaar, Temple, or Dungeon [Level#] (max " + itoa(rpg.MaxDungeonLevel) + ")" + quest.Ansi.End() + "\n")
		destinations := []string{"Dungeon", "Home", "City-Hall", "Quest", "Bazaar", "Temple"}
		for i := 1; i <= rpg.MaxDungeonLevel; i++ {
			destinations = append(destinations, "Dungeon "+itoa(i))
		}
		gotoDest := quest.ChooseFromList("Town> ", destinations, false, rpg.Character, []string{"sheet", "help", "equip"})
		switch {
		case gotoDest == "Home":
			quest.SendToConsole("You returned home, " + quest.Ansi.Bold() + " game is saved " + quest.Ansi.End() + "- you had a good night sleep.\n")
			rpg.Character.Sleep()
			_ = quest.Save(rpg)
		case gotoDest == "City-Hall" || gotoDest == "Quest":
			quest.SendToConsole("You head to the City-Hall.\n")
			rpg.Questhall()
		case gotoDest == "Bazaar":
			quest.SendToConsole("You head into the shop.\n")
			rpg.VisitShop()
		case gotoDest == "Temple":
			quest.SendToConsole("You head into the Temple.\n")
			rpg.VisitShrine()
		default:
			parts := strings.Fields(gotoDest)
			rpg.Destination("start")
			if len(parts) == 1 && parts[0] == "Dungeon" {
				rpg.DungeonLevel = 1
			} else if len(parts) >= 2 {
				if n, err := atoi(parts[1]); err == nil {
					rpg.DungeonLevel = n
				}
			}
			quest.SendToConsole("You head into the Dungeon, level " + itoa(rpg.DungeonLevel) + ".\n")
			dungeon(rpg)
		}
	}
}

func dungeon(rpg *quest.RPG) {
	dothis := ""
	for dothis != "Leave" {
		if rpg.Character.Dead {
			return
		}
		var actions []string
		if rpg.Whereareyou == "start" {
			actions = []string{"Explore", "Leave"}
		} else {
			actions = []string{"Explore", "Backtrack"}
		}
		quest.SendToConsole("You're in the dank dark dungeon. What do you want to do?\nOptions: " + strings.Join(actions, ", ") + "\n")
		dothis = quest.ChooseFromList("Dungeon> ", actions, false, rpg.Character, []string{"sheet", "help", "equip"})
		switch {
		case dothis == "Leave":
			if rpg.Whereareyou != "start" {
				quest.SendToConsole("You can't leave from here; you have to backtrack to the start of the level.\n")
				dothis = ""
			} else {
				rpg.Destination("town")
				quest.SendToConsole("You head back to town.\n")
			}
		case dothis == "Backtrack":
			if rpg.Whereareyou == "start" {
				quest.SendToConsole("You're already at the beginning of the level, Captain Redundant.\n")
			} else if rpg.CheckBacktrack() {
				quest.SendToConsole("You successfully find your way back to the beginning of the level.\n")
				rpg.Destination("start")
			} else {
				quest.SendToConsole("On your way back, you get lost! You find yourself in another room of the dungeon...\n")
				rpg.Destination("dungeon")
				rpg.Explore()
			}
		case dothis == "Explore":
			rpg.Destination("dungeon")
			rpg.Explore()
			if rpg.Character.Dead {
				deadchar(rpg)
				return
			}
		}
	}
}

func deadchar(rpg *quest.RPG) {
	quest.SendToConsole("What would you like to do? Options: Generate (a new character), Load, Quit\n")
	dothis := quest.ChooseFromList("Dead> ", []string{"Generate", "Load", "Quit"}, false, rpg.Character, []string{"sheet", "help"})
	switch dothis {
	case "Quit":
		quest.ConfirmQuit()
		deadchar(rpg)
	case "Load":
		if loaded := quest.Load(rpg.PlayerName); loaded != nil {
			quest.SendToConsole("Game successfully loaded!\nYou begin in the town square.\n")
			loaded.Character.TellChar()
			loaded.Destination("town")
			town(loaded)
			return
		}
		quest.SendToConsole("I'm sorry, that didn't work... maybe you deleted the save file? Anyway...\n")
		deadchar(rpg)
	case "Generate":
		rpg = generate(rpg)
		quest.SendToConsole("You begin in the town square.\n")
		town(rpg)
	}
}

func generate(rpg *quest.RPG) *quest.RPG {
	quest.SendToConsole("Time to make a new character! It'll be saved under this player name.\n")
	rpg.Character.Chargen(rpg.PlayerName)
	_ = quest.Save(rpg)
	msg := "In the town of North Granby, the town militia has recently discovered that the plague of monsters harrassing the townspeople originates from a nearby dungeon crammed with nasties. As the resident adventurer, the Mayor of North Granby (a retired adventurer by the name of Sir Percival) has recruited you to clear out the dungeon."
	quest.SendToConsole(quest.WordWrap(msg, 70) + "\n")
	return rpg
}

func itoa(i int) string { return fmt.Sprintf("%d", i) }

func atoi(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
