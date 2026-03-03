package commands

import (
	"context"
	"fmt"
	"os"
)

func handlerUsers(s *State, cmd Command) error {
	users, err := s.DB.GetUsers(context.Background())

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for _, user := range users {
		if user.Name == s.Config.CurrentUserName {
			fmt.Println("*", user.Name, "(current)")
		} else {
			fmt.Println("*", user.Name)
		}
	}

	return nil
}
