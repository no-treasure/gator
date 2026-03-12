package commands

import (
	"context"
	"fmt"
	"os"
)

func handlerFeeds(s *State, cmd Command) error {
	feeds, reqErr := s.DB.GetFeeds(context.Background())

	if reqErr != nil {
		fmt.Println(reqErr)
		os.Exit(1)
	}

	for _, feed := range feeds {
		fmt.Println("-------------")
		fmt.Println("-", feed.Name)
		fmt.Println("-", feed.Url)

		if feed.Username.Valid {
			fmt.Println("-", feed.Username.String)
		}
	}

	return nil
}
