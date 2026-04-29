package commands

import (
	"context"
	"errors"
	"fmt"
	"os"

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

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, c Command) error {
		user, err := s.DB.GetUser(context.Background(), s.Config.CurrentUserName)

		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		return handler(s, c, user)
	}
}

func CreateCommands() commands {
	c := commands{}

	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	c.register("feeds", handlerFeeds)

	c.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	c.register("follow", middlewareLoggedIn(handlerFollow))
	c.register("following", middlewareLoggedIn(handlerFollowing))
	c.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	c.register("browse", middlewareLoggedIn(handlerBrowse))

	return c
}
