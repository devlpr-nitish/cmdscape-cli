package api

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type Device struct {
	ID         uint   `json:"id"`
	DeviceName string `json:"device_name"`
	ShellType  string `json:"shell_type"`
}

type LoginData struct {
	Token  string `json:"token"`
	User   User   `json:"user"`
	Device Device `json:"device"`
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
	ShellType  string `json:"shell_type"`
}

type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message"`
}

type Error struct {
	StatusCode int
	Message    string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("request failed with status %d", e.StatusCode)
	}
	return "request failed"
}
