package commands

import (
	"context"
	"fmt"
	"os"
)

func handlerReset(s *State, cmd Command) error {
	err := s.DB.DropUsers(context.Background())

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	errFeeds := s.DB.DropFeeds(context.Background())

	if errFeeds != nil {
		fmt.Println(errFeeds)
		os.Exit(1)
	}

	feedFollowsErr := s.DB.DropFeedFollows(context.Background())

	if feedFollowsErr != nil {
		fmt.Println(feedFollowsErr)
		os.Exit(1)
	}

	fmt.Println("Reset complete!")

	return nil
}
