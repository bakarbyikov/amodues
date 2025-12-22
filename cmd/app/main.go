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
	userApi := bootstrap.InitUserServiceAPI(userService)

	eventProducer := bootstrap.InitEventProducer(cfg)
	parserService := bootstrap.InitParserService(userService, cfg)
	mailService := bootstrap.InitMailService(eventProducer, parserService, cfg)

	mailProcessor := bootstrap.InitMailProcessor(mailService)
	mailConsumer := bootstrap.InitMailConsumer(mailProcessor, cfg)

	bootstrap.AppRun(*userApi, mailConsumer)
}
