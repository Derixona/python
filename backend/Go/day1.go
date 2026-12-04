package main

import (
	"fmt"
	"strconv"
	"time"
)

type StatusCode int

const (
	StatusOK          StatusCode = 200
	StatusCreated     StatusCode = 201
	StatusBadRequest  StatusCode = 400
	StatusForbidden   StatusCode = 403
	SatusUnauthorized StatusCode = 401
	StatusNotFound    StatusCode = 404
	StatusServerError StatusCode = 500
)

func (s StatusCode) IsError() bool {
	return s >= 400
}

func main() {

	method := "POST"
	path := "/api/login"
	status := SatusUnauthorized
	latency := 12500 * time.Microsecond
	bytesSent := 128
	authenticated := false
	timestamp := time.Now().Format(time.RFC3339)

	fmt.Printf("%s | %s %s | %d | %.2fms | %d bytes | auth=%t | error=%t\n", timestamp, method, path, status, latency.Seconds()*1000, bytesSent, authenticated, status.IsError())

	fmt.Println(PasrseStatus("99999"))
	fmt.Println(PasrseStatus("200"))
}

func PasrseStatus(s string) (StatusCode, error) {

	n, err := strconv.Atoi(s)

	if err != nil {

		return 0, fmt.Errorf("invalid status code %q : %w", s, err)
	}

	if s <= "1" || s >= "9999" {
		return 0, fmt.Errorf("invalid statuscode range : %q", s)
	}

	return StatusCode(n), nil
}
