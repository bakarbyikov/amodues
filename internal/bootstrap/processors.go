package bootstrap

import (
	"github.com/Domenick1991/students/internal/services/mailService"
	mailprocessor "github.com/Domenick1991/students/internal/services/processors/mail_processor"
	studentsinfoprocessor "github.com/Domenick1991/students/internal/services/processors/students_info_processor"
	"github.com/Domenick1991/students/internal/services/studentsService"
)

func InitStudentsInfoProcessor(studentService *studentsService.StudentService) *studentsinfoprocessor.StudentsInfoProcessor {
	return studentsinfoprocessor.NewStudentsInfoProcessor(studentService)
}

func InitMailProcessor(
	mailService *mailService.MailService,
) *mailprocessor.MailProcessor {
	return mailprocessor.NewStudentsInfoProcessor(mailService)
}
