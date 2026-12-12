package main

import (
	"fmt"
	"log"
	projects "myproject/Projects"
	"net/http"

	"time"
)

func main() {

	//
	method := "post"
	path := "/api/login"
	user_name, pass_word := "drixxy", "short"
	status := projects.StatusBadRequest
	latency := 12500 * time.Microsecond
	bytesSent := 128
	authenticated := false
	timestamp := time.Now().Format(time.RFC3339)
	fmt.Printf("%s | %s %s | %d | %.2fms | %d bytes | auth=%t | error=%t\n", timestamp, method, path, status, latency.Seconds()*1000, bytesSent, authenticated, status.IsError())

	err := projects.FirstError(
		projects.ValidateMethod(method),
		projects.ValidatePath(path),
		projects.ValidateLogin(user_name, pass_word),
	)

	if err != nil {
		fmt.Println("400 Bad Request:", err)
		return
	}
	fmt.Println("Request is valid")

	// Day 2
	n := 5
	sum := SquareOfSum(n)
	multiply := SumOfSquares(n)
	difference := Difference(sum, multiply)
	fmt.Println(difference)

	//Day 3
	day3()

	//Day 4

	loOp()

	//Json
	encodeJson()

	//Read
	read()
	//TaskFlow
	//initiAliazation()

	//newTaskHandler
	tasks := []Task{}
	handler := newTaskHandler(tasks)
	log.Fatal(http.ListenAndServe(":8080", handler))
}
