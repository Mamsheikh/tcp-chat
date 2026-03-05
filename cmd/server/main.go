package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mamsheikh/tcp-chat/internal/server"
)

func main() {

	go func() {
		http.ListenAndServe(":6060", nil)
	}()
	srv, err := server.NewServer(":8080")
	if err != nil {
		panic(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-sig
		fmt.Println("Signal received, gracefully shutting down")
		srv.Stop()
	}()

	srv.Start()
}
