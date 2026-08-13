# Rashwan Roulette

A small Go CLI that randomly picks a team member—like spinning a roulette wheel. Pick a team, get a random name, and run another round or exit.

## Features

- Load teams and members from a JSON file (teams.json)
- Interactive team selection from the terminal
- Random member selection per round
- Run multiple rounds without restarting

## Requirements

- [Go 1.23+](https://go.dev/dl/)

## Quick Start

### Run from source

```bash
go run .
```

### Build and run

```bash
go build -o rashwan-roulette .
./rashwan-roulette
```

On Windows:

```powershell
go build -o rashwan-roulette.exe .
.\rashwan-roulette.exe
```

`teams.json` must be in the same directory as the binary when you run the built executable.

## Usage

1. Start the program.
2. Choose a team by number from the list.
3. The app prints a randomly selected member.
4. Type `another` and press Enter to play again, or press Enter alone to exit.

Example:

```
Available Teams:
1. core
2. voip
Select Team: 1
Selected member: /̸̅̅ ̆̅ ̅̅ ̅̅  ⌯⁍ Ahmed Ali

Write 'another' to retry.
Press Enter to exit.
>
```

## Team Configuration

Teams live in `teams.json` at the project root (or next to the binary). Each key is a team name; each value is an array of member names.

```json
{
  "team1": [
    "Ahmed Ali",
    "Omar Ahmed"
  ],
  "team2": [
    "Mohsen Hassan",
    "Kareem Mohamed"
  ]
}
```

- Add or remove teams by editing the top-level keys.
- Add or remove members inside each team's array.
- Empty teams are allowed; the app will report that the team has no members.

## Project Structure

```
Rashwan-Roulette/
├── main.go       # CLI logic and roulette flow
├── teams.json    # Team and member data
├── go.mod
└── README.md
```

## License

This project is for internal team use. Add a license here if you plan to distribute it publicly.
