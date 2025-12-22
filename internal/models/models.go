package models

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
