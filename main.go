package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/no-treasure/gator/internal/commands"
	"github.com/no-treasure/gator/internal/config"
	"github.com/no-treasure/gator/internal/database"
)

func main() {
	c, err := config.Read()

	if err != nil {
		fmt.Println(err)

		os.Exit(1)
	}

	db, err := sql.Open("postgres", c.DbUrl)

	if err != nil {
		fmt.Println(err)

		os.Exit(1)
	}

	dbQueries := database.New(db)

	s := commands.State{Config: &c, DB: dbQueries}

	cmds := commands.CreateCommands()

	if len(os.Args) < 2 {
		fmt.Println("Error arguments count")

		os.Exit(1)
	}

	commandName := os.Args[1]

	cmd := commands.Command{Name: commandName, Args: os.Args[2:]}

	cmdError := cmds.Run(&s, cmd)

	if cmdError != nil {
		fmt.Println(cmdError)

		os.Exit(1)
	}

}
