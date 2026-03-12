package commands

import (
	"errors"

	_ "github.com/lib/pq"
	"github.com/no-treasure/gator/internal/config"
	"github.com/no-treasure/gator/internal/database"
)

type CmdName = string

type Command struct {
	Name CmdName
	Args []string
}

type State struct {
	Config *config.Config
	DB     *database.Queries
}

type CmdHandler = func(*State, Command) error

type commands struct {
	handlers map[CmdName]CmdHandler
}

func (c *commands) Run(s *State, cmd Command) error {
	command, ok := c.handlers[cmd.Name]

	if !ok {
		return errors.New("There is no such command to run: " + cmd.Name)
	}

	return command(s, cmd)
}

func (c *commands) register(name string, f func(*State, Command) error) {
	if c.handlers == nil {
		c.handlers = map[CmdName]CmdHandler{
			name: f,
		}
	} else {
		c.handlers[name] = f
	}

}

func CreateCommands() commands {
	c := commands{}

	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	c.register("addfeed", handlerAddFeed)
	c.register("feeds", handlerFeeds)
	c.register("follow", handlerFollow)
	c.register("following", handlerFollowing)

	return c
}
