package main

import (
	"fmt"
	"todo-list/pkg"
)

func main() {
	tok, err := pkg.GenerateJWT(1, "me", "secret", 24)
	if err != nil {
		fmt.Println(err)
		return
	}

	cl, err := pkg.VerifyJWT(tok, "secret")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(cl)
}
