package main

import (
	"fmt"
	"os"

	"github.com/Domenick1991/students/config"
	"github.com/Domenick1991/students/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	userStorage := bootstrap.InitPGStorage(cfg)
	userService := bootstrap.InitUserService(userStorage, cfg)
	// studentsInfoProcessor := bootstrap.InitStudentsInfoProcessor(userService)
	// studentsinfoupsertconsumer := bootstrap.InitStudentInfoUpsertConsumer(
	// 	cfg, studentsInfoProcessor,
	// )
	studentsApi := bootstrap.InitUserServiceAPI(userService)

	bootstrap.AppRun(*studentsApi)
}
