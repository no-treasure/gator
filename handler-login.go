package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("!ERROR!: Username argument expected")
	}

	username := cmd.Args[0]

	err := s.Config.SetUser(username)

	if err != nil {
		return err
	}

	fmt.Println("You are successfully logged in!")

	return nil
}
