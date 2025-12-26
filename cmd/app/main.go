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

	cache := bootstrap.InitRedisStorage(cfg)
	pg := bootstrap.InitPGStorage(cfg)
	userStorage := bootstrap.InitCachedStorage(cfg, pg, cache)
	userService := bootstrap.InitUserService(userStorage, cfg)
	userApi := bootstrap.InitUserServiceAPI(userService)

	eventProducer := bootstrap.InitEventProducer(cfg)
	parserService := bootstrap.InitParserService(cfg)
	mailService := bootstrap.InitMailService(eventProducer, parserService, userService, cfg)

	mailProcessor := bootstrap.InitMailProcessor(mailService)
	mailConsumer := bootstrap.InitMailConsumer(mailProcessor, cfg)

	bootstrap.AppRun(*userApi, mailConsumer)
}
