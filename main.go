package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/no-treasure/gator/internal/config"
	"github.com/no-treasure/gator/internal/database"
)

type state struct {
	Config *config.Config
	db     *database.Queries
}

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

	s := state{Config: &c, db: dbQueries}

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
