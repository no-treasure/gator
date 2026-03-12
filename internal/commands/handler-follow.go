package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/no-treasure/gator/internal/database"
)

func handlerFollow(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("!ERROR!: url argument expected")
	}

	url := cmd.Args[0]

	feed, feedErr := s.DB.GetFeed(context.Background(), url)

	if feedErr != nil {
		fmt.Println(feedErr)
		os.Exit(1)
	}

	user, userErr := s.DB.GetUser(context.Background(), s.Config.CurrentUserName)

	if userErr != nil {
		fmt.Println(userErr)
		os.Exit(1)
	}

	res, err := s.DB.CreateFeedFollow(context.Background(),
		database.CreateFeedFollowParams{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    user.ID,
			FeedID:    feed.ID,
		})

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println(res.UserName, "! You are successfully followed on", res.FeedName)

	return nil
}
