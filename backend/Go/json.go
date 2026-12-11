package main

import (
	"encoding/json"
	"fmt"
)

// Using json in Go (Basic Examples)

type Student struct {
	Name      string
	Class     string
	Age       int
	Graduated bool
}

func encodeJson() {

	//Encoding from from Go struct data type to json
	student_data, err := json.Marshal(Student{"Gabriel", "jss1", 20, false})
	if err != nil {
		fmt.Errorf("Error:%w", err)
		return
	}

	fmt.Println(string(student_data))

	//Decoding from json to Go struct data type
	json_data := []byte(`{"Name": "Gabriel", "Class": "jss1", "Age": 20, "Graduated": false}`)

	var studentData Student

	if err := json.Unmarshal(json_data, &studentData); err != nil {
		fmt.Errorf("Error:%w", err)
		return
	}

	fmt.Printf("%+v\n", &studentData)

	//Encoding from from Go struct data type to json and specifying the indentation behaviour
	data, err := json.MarshalIndent(studentData, "", "    ")
	if err != nil {
		fmt.Errorf("Error: %w", err)
	}
	fmt.Println(string(data))
}
