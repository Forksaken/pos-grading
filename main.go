package main

import (
	"fmt"
	"os"

	"pos-grading/application"
	"pos-grading/domain"
	"pos-grading/infrastructure"
)

type container struct {
	console *infrastructure.Console
}

func newContainer() (*container, error) {
	repository := &infrastructure.JSONRepository{Path: "data.json"}
	if _, err := repository.Load(); err != nil {
		return nil, err
	}
	exporter := infrastructure.CSVExporter{}
	calculator := domain.FinalCalculator{Strategy: domain.AllCriteria{}}
	app := application.NewFacade(repository, exporter, calculator)
	console := infrastructure.NewConsole(app, os.Stdin, os.Stdout)
	return &container{console: console}, nil
}

func main() {
	dependencies, err := newContainer()
	if err == nil {
		err = dependencies.console.Run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}
