package models

import (
	"encoding/json"
	"fmt"
)

type StudentInfo struct {
	ID    uint64
	Name  string
	Email string
	Age   uint64
}

type UserInfo struct {
	Email string
	Name  string
}

type Mail struct {
	Reciever string
	Text     string
}

func (s Mail) String() string {
	return fmt.Sprintf("Mail from %v: %s", s.Reciever, s.Text)
}

type Event struct {
	ID       uint64
	Unit     string
	Topic    string
	Start    int64
	End      int64
	Location string
	Lecturer string
	Group    string
	Type     string
}

func (s Event) String() string {
	oleg, _ := json.Marshal(s)
	return string(oleg)
}

type UserEvents struct {
	Username string
	Events   []*Event
}
