package main

import (
	"fmt"
	"smol-url/internal/config"
)

func main() {
	cfg := config.MustLoad()

	fmt.Printf("%+v", cfg)
}
