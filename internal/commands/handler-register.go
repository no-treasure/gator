package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/no-treasure/gator/internal/database"
)

func handlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("!ERROR!: Username argument expected")
	}

	username := cmd.Args[0]

	newUser, err := s.DB.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	})

	if err != nil {
		fmt.Println("User with this name already exist")
		os.Exit(1)
	}

	s.Config.SetUser(newUser.Name)

	fmt.Println("You are successfully registered!")

	return nil
}
