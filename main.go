package main

import (
	"fmt"

	"github.com/no-treasure/gator/internal/config"
)

func main() {
	c, err := config.Read()

	c.SetUser("lane")

	c2, err := config.Read()

	fmt.Println(c2, err)
}
