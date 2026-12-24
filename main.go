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
	if err := database.SeedCategories(db); err != nil {
		return err
	}
	userRepo := repository.NewUserRepo(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)
	bookRepo := repository.NewBookRepo(db)
	categoryRepo := repository.NewCategoryRepo(db)
	bookService := service.NewBookService(bookRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	billService := service.NewBillService(repository.NewBillRepo(db), bookRepo, categoryRepo)
	return router.New(
		userHandler, userService,
		handler.NewBookHandler(bookService),
		handler.NewCategoryHandler(categoryService),
		handler.NewBillHandler(billService),
	).Run(cfg.Addr)
}

//export MYSQL_DSN='pg002:2002@tcp(127.0.0.1:3306)/pg002?charset=utf8mb4&parseTime=True&loc=Local'
