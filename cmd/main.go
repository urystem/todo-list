package main

import (
	"fmt"
	"log"
	"todo-list/pkg"

	"github.com/subosito/gotenv"
)

func main() {
	// Загружаем .env файл (можно пропустить, если env уже заданы)
	if err := gotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	cfg, err := pkg.LoadConfig()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(cfg)
}
