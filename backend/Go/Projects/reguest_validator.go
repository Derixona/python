package main

import "fmt"

func ValidateUsername(name string) error {
	fmt.Println("hi")
	return nil
}

/*
func ValidateAge(age int) error
func ValidateEmail(email string) (string, error) // returns the cleaned (trimmed, lowercased) email
func ValidateRequest(username string, age int, email string) []error
*/
