package commands

import (
	"context"
	"fmt"
	"strconv"

	"github.com/no-treasure/gator/internal/database"
)

// Add the browse command. It should take an optional "limit" parameter. If it's not provided, default the limit to 2. Print the posts in the terminal.
func handlerBrowse(s *State, cmd Command, user database.User) error {
	limit := int32(2)

	if len(cmd.Args) > 0 {
		parsed, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = int32(parsed)
	}

	posts, err := s.DB.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})

	if err != nil {
		return err
	}

	if len(posts) == 0 {
		fmt.Println("Posts is empty")
	}

	for _, post := range posts {
		fmt.Printf("* %s\n", post.Title)
		fmt.Printf("  %s\n", post.Url)
		fmt.Printf("  %s\n\n", post.PublishedAt.Format("Mon, 02 Jan 2006"))
	}

	return nil
}
