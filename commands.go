package main

import "fmt"


type command struct {
	name      string
	arguments []string
}


type commands struct {
	cliCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	function, exists := c.cliCommands[cmd.name]
	if exists {
		return function(s, cmd)
	}
	return fmt.Errorf("command '%s' does not exist!", cmd.name)
}

func (c *commands) register(name string, f func(*state, command)error) {
	c.cliCommands[name] = f
}
