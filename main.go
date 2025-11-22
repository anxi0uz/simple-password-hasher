package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func Hash(s string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(s), 12)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
func main() {
	fmt.Println("Enter the password")
	var pass string
	fmt.Scanf("%d", &pass)
	hash, err := Hash(pass)
	if err != nil {
		fmt.Println("Error to hash password", err.Error())
	}
	fmt.Println(hash)
}
