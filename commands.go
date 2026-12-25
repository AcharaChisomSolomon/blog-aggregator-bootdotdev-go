package main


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
	return nil
}

func (c *commands) register(name string, f func(*state, command)error) {
	c.cliCommands[name] = f
}
