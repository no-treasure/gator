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

func handlerAddFeed(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("!ERROR!: feed name argument expected")
	}

	name := cmd.Args[0]

	if len(cmd.Args) == 1 {
		return errors.New("!ERROR!: feed url argument expected")
	}

	url := cmd.Args[1]

	user := s.Config.CurrentUserName

	reqUser, userErr := s.DB.GetUser(context.Background(), user)

	if userErr != nil {
		fmt.Println("There is no such user with this name")
		os.Exit(1)
	}

	newFeed, reqErr := s.DB.CreateFeed(context.Background(), database.CreateFeedParams{
		Name:      name,
		Url:       url,
		UserID:    uuid.NullUUID{UUID: reqUser.ID, Valid: true},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ID:        uuid.New(),
	})

	if reqErr != nil {
		fmt.Println(reqErr)
		os.Exit(1)
	}

	fmt.Println("You are successfully add feed!")
	fmt.Println(newFeed.Name)
	fmt.Println(newFeed.Url)
	fmt.Println(newFeed.UserID)

	return nil
}
