package main

import "errors"

type CmdName = string

type command struct {
	Name CmdName
	Args []string
}

type CmdHandler = func(*state, command) error

type commands struct {
	handlers map[CmdName]CmdHandler
}

func (c *commands) run(s *state, cmd command) error {
	command, ok := c.handlers[cmd.Name]

	if !ok {
		return errors.New("There is no such command to run: " + cmd.Name)
	}

	return command(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	if c.handlers == nil {
		c.handlers = map[CmdName]CmdHandler{
			name: f,
		}
	} else {
		c.handlers[name] = f
	}

}

func createCommands() commands {
	c := commands{}

	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)

	return c
}
