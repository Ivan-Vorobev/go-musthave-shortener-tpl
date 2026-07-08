package main

import (
	"Ivan-Vorobev/go-musthave-shortener-tpl/internal/config"
	"Ivan-Vorobev/go-musthave-shortener-tpl/internal/handler"
	"net/http"
)

func main() {
	conf := config.LoadConfiguration()

	router := handler.NewRouter(conf)

	err := http.ListenAndServe(conf.ServerAddress, router)
	if err != nil {
		panic(err)
	}
}
