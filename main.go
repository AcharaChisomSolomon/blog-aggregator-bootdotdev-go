package main

import (
	"fmt"
	"os"

	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/config"
)


type state struct {
	cfg *config.Config
}


func main() {
	c := config.Read()
	currentState := state{cfg: &c}

	cliCommands := commands{cliCommands: map[string]func(*state, command) error{}}
	cliCommands.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Println("no command given!!!")
		os.Exit(1)
	}

	currentCommand := command{ name: os.Args[1], arguments: os.Args[2:]}
	err := cliCommands.run(&currentState, currentCommand)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
