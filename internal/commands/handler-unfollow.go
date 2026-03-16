package commands

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/no-treasure/gator/internal/database"
)

func handlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("!ERROR!: url argument expected")
	}

	url := cmd.Args[0]

	feed, feedErr := s.DB.GetFeed(context.Background(), url)

	if feedErr != nil {
		fmt.Println(feedErr)
		os.Exit(1)
	}

	err := s.DB.DeleteFeedFollow(context.Background(),
		database.DeleteFeedFollowParams{
			UserID: user.ID,
			FeedID: feed.ID,
		})

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("! You are successfully unfollowed from", url)

	return nil
}
