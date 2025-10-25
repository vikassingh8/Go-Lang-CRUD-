package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vikassingh8/Go/internal/config"
	student "github.com/vikassingh8/Go/internal/http/handlers/students"
	"github.com/vikassingh8/Go/internal/storage/sqlite"
)

func main() {
	conf := config.MustLoad()
	storage, err:=sqlite.New(conf)
	if err!=nil{
		log.Fatal(err)
	}
	slog.Info("storage initialized")
	_ = storage


	router := http.NewServeMux()
	router.HandleFunc("POST /api/v1/students", student.New(storage))
	router.HandleFunc("GET /api/v1/students/{id}", student.GetByID(storage))
	server := http.Server{
		Addr:    conf.Address,
		Handler: router,
	}

	done:=make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt,syscall.SIGINT,syscall.SIGTERM)

	slog.Info("server start",slog.String("address",conf.Address))
	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}()


		<-done
		slog.Info("shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		server.Shutdown(ctx)
}

