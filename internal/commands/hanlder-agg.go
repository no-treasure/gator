package commands

import (
	"context"
	"fmt"
)

func handlerAgg(s *State, cmd Command) error {
	res, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")

	if err != nil {
		return err
	}

	fmt.Println(res)

	return nil
}
