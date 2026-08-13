package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)

func main() {
	fmt.Printf(` ̿ ̿'̿'\̵͇̿\ Rashwan Roulette /̵͇̿̿/’̿’̿ ̿ ̿̿`)
	fmt.Println(`
⠀⠀⠀⣿⡏⡏⡏⡏⡏⡏⡏⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷
⠀⠀⠀⣿⢸⡇⡇⡇⡇⢸⡇⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡟
⠀⠀⠀⠉⠙⣿⣿⣿⣿⣿⣿⣿⣿⡿⢿⡿⠿⢿⣿⡿⠿⠿⠿⠿⠿⠛⠛⠛⠃
⠀⠀⠀⠀⠀⣿⣿⣿⣿⣿⣿⣿⣿⠲⡸⣄⠀⠀⣿⠃⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⣸⣿⣿⣿⣿⣿⠀⡿⠛⠿⠿⠻⠶⠿⠿⠇⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⣴⣿⣿⣿⣿⣿⣿⣿⡇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⣼⣿⣿⣿⣿⣿⣿⣿⡏⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⢸⣿⣿⣿⣿⣿⣿⣿⡟⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠻⡯⣭⣭⣭⣭⣥⡿⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠛⠛⠓⠛⠛⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
	`)

	runRoulette()
}

func runRoulette() {
	for {
		playRound()

		var retry string

		fmt.Print("\nWrite 'another' to retry.\nPress Enter to exit.\n> ")
		fmt.Scanln(&retry)

		if retry != "another" {
			break
		}
	}
}

func playRound() {
	var teams map[string][]string

	loadTeams(&teams)

	teamNames := printTeamMenu(teams)

	choice := selectTeam(teamNames)

	if choice == -1 {
		fmt.Println("Invalid team.")
		return
	}

	pickAndAnnounceMember(teams, teamNames, choice)
}

func loadTeams(teams *map[string][]string) {
	data, err := os.ReadFile("./teams.json")
	if err != nil {
		fmt.Println("couldn't find teams.json, put it next to the binary")
		os.Exit(1)
	}

	err = json.Unmarshal(data, teams)
	if err != nil {
		panic(err)
	}
}

func printTeamMenu(teams map[string][]string) []string {
	fmt.Printf("Available Teams:\n")

	i := 1

	teamNames := make([]string, 0, len(teams))

	for name := range teams {
		fmt.Printf("%d. %s\n", i, name)
		teamNames = append(teamNames, name)
		i++
	}

	return teamNames
}

func selectTeam(teamNames []string) int {
	var choice int
	fmt.Printf("Select Team: ")
	fmt.Scanln(&choice)

	if choice < 1 || choice > len(teamNames) {
		return -1
	}

	return choice
}

func pickAndAnnounceMember(teams map[string][]string, teamNames []string, choice int) {
	team := teamNames[choice-1]
	members := teams[team]

	if len(members) == 0 {
		fmt.Println("This team has no members.")
		return
	}

	member := members[rand.Intn(len(members))]

	fmt.Printf("Selected member:  ̸/̸̅̅ ̆̅ ̅̅ ̅̅ ⌯⁍ %s\n", member)
}
