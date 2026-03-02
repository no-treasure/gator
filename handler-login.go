package main

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("!ERROR!: Username argument expected")
	}

	username := cmd.Args[0]

	user, reqErr := s.db.GetUser(context.Background(), username)

	if reqErr != nil {
		fmt.Println("There is no such user with this name")
		os.Exit(1)
	}

	err := s.Config.SetUser(user.Name)

	if err != nil {
		return err
	}

	fmt.Println("You are successfully logged in!")

	return nil
}
