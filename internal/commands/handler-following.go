package commands

import (
	"context"
	"fmt"
	"os"
)

func handlerFollowing(s *State, cmd Command) error {
	res, err := s.DB.GetFeedFollowsForUser(context.Background(), s.Config.CurrentUserName)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for _, follow := range res {
		fmt.Println("-", follow.FeedName)
	}

	return nil
}
