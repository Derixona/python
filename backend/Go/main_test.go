package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetTaskReturnsOK(t *testing.T) {
	initialTask := []Task{
		{ID: 1, Title: "Practice testing", Done: false},
	}

	handler := newTaskHandler(initialTask)

	request := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}

	var got []Task

	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("could not read response json: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d tasks, want 1", len(got))
	}

	if got[0].Title != "Practice testing" {
		t.Errorf("got title %q, want %q,", got[0].Title, "Practice testing")
	}
}

func TestPostTaskCreated(t *testing.T) {
	handler := newTaskHandler([]Task{})

	request := httptest.NewRequest(
		http.MethodPost, "/tasks", strings.NewReader(`{"title":"Learn tests"}`),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("got status %d want %d", response.Code, http.StatusCreated)
	}
	var got Task
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("could not read response JSON: %v", err)
	}
	if got.Title != "Learn tests" {
		t.Errorf("got title %q, want %q", got.Title, "Learn tests")
	}
}

func TestTaskRejectsBlankTitle(t *testing.T) {
	handler := newTaskHandler([]Task{})

	request := httptest.NewRequest(
		http.MethodPost, "/tasks", strings.NewReader(`{"title":"   "}`),
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestPutPasReturnsMethodNotAllowed(t *testing.T) {
	handler := newTaskHandler([]Task{})

	request := httptest.NewRequest(http.MethodPut, "/tasks", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestInvalidJson(t *testing.T) {
	handler := newTaskHandler([]Task{})

	request := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusBadRequest)
	}

}

func CheckBlankTitle(t *testing.T) {
	handler := newTaskHandler([]Task{})
	request := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"   "}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusBadRequest)
	}

	request := httptest.NewRequest(http.MethodGet, "/tasks", strings.NewReader(`{"title":"}`))
}
