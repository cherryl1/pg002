package main

import (
	"log"

	"pg002/config"
	"pg002/database"
	"pg002/handler"
	"pg002/repository"
	"pg002/router"
	"pg002/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.New(cfg)
	if err != nil {
		return err
	}
	defer database.Close(db)
	if err := database.Migrate(db); err != nil {
		return err
	}

	userRepo := repository.NewUserRepo(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)
	bookService := service.NewBookService(repository.NewBookRepo(db))
	return router.New(userHandler, userService, handler.NewBookHandler(bookService)).Run(cfg.Addr)
}
