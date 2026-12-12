package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

/* initiAliazation() {

	tasks := []Task{
		{ID: 1, Title: "Write a function", Done: false},
		{ID: 2, Title: "Coding in Go", Done: false},
	}

	tasks = addTask(tasks, Task{ID: 3, Title: "Going home", Done: false})
	listTasks(tasks)

	found := completeTask(tasks, 1)
	fmt.Println("Task Found: ", found)
	listTasks(tasks)

	nextID := len(tasks) + 1
	var tasksMu sync.Mutex

}*/

func addTask(tasks []Task, task Task) []Task {
	return append(tasks, task)
}

func listTasks(tasks []Task) {

	for _, task := range tasks {
		fmt.Printf("[%d], [%s], [%t]\n", task.ID, task.Title, task.Done)
	}
}

func completeTask(tasks []Task, id int) bool {

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			return true
		}
	}
	return false
}

func newTaskHandler(initialTask []Task) http.Handler {
	tasks := initialTask
	nextID := len(tasks) + 1
	var tasksMu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			tasksMu.Lock()
			err := json.NewEncoder(w).Encode(tasks)
			tasksMu.Unlock()

			if err != nil {
				log.Printf("could not encode Task: %v", err)
			}
			return

		} else if r.Method == http.MethodPost {

			var input struct {
				Title string `json:"title"`
			}

			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				http.Error(w, "Invalid json", http.StatusBadRequest)
				return
			}

			if strings.TrimSpace(input.Title) == "" {
				http.Error(w, "please send a title", http.StatusBadRequest)
				return
			}
			tasksMu.Lock()
			created := Task{
				ID:    nextID,
				Title: strings.TrimSpace(input.Title),
				Done:  false,
			}
			tasks = addTask(tasks, created)
			nextID++
			tasksMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			if err := json.NewEncoder(w).Encode(created); err != nil {
				log.Printf("could not encode created task: %v", err)
			}
			return

		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

	})
	return mux
}
