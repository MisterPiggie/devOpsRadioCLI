package main

import (
	"log"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	player, err := makeAPlayer("https://devopsradio.ru/radio/stream")
	if err != nil {
		log.Fatal(err)
	}
	defer player.cmd.Process.Kill()

	m := Model{
		volume: 70,
		player: player,
	}

	if _, err = tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}
