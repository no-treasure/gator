package main

import (
	"fmt"
	"os"

	"github.com/no-treasure/gator/internal/config"
)

type state struct {
	Config *config.Config
}

func main() {
	c, err := config.Read()

	if err != nil {
		fmt.Println(err)

		os.Exit(1)
	}

	s := state{Config: &c}

	cmds := createCommands()

	if len(os.Args) < 2 {
		fmt.Println("Error arguments count")

		os.Exit(1)
	}

	commandName := os.Args[1]

	cmd := command{Name: commandName, Args: os.Args[2:]}

	cmdError := cmds.run(&s, cmd)

	if cmdError != nil {
		fmt.Println(cmdError)

		os.Exit(1)
	}

}
