package main

import (
	"fmt"
	"os"
)

// checkError print out an error message if an error was found.
func checkError(e error) {
	if e != nil {
		fmt.Errorf("Error: %w", e)
		return
	}

}

func read() {

	//Read a from a file
	data, err := os.ReadFile("myFile.txt")
	checkError(err)
	fmt.Println(string(data))

	//write to a file
	err1 := os.WriteFile("myfile.txt", data, 0644)
	checkError(err1)
	fmt.Println("file Write successfully")

}

/*
 4 = r (read)
2 = w (write)
1 = x (execute)
*/
