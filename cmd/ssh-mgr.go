package main

import (
	"log"
	"ssh-mgr/internal/config_man"
	"ssh-mgr/internal/ui/connector"
	"ssh-mgr/internal/ui/selector"
	"time"
)

func main() {
	// Load servers
	servers, err := config_man.Load("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	// Select server
	sel := selector.SurveySelector{Timeout: 1200 * time.Millisecond}
	srv, err := sel.Select(servers)
	if err != nil {
		log.Fatal(err)
	}

	// Connect to server
	conn := connector.New()

	// Option 1: Use cmd.Run() - keeps your Go process alive
	//if err := conn.Connect(srv); err != nil {
	//	log.Fatal(err)
	//}

	//Option 2: Use syscall.Exec() - replaces your Go process with SSH (cleaner)
	if err := conn.ConnectWithExec(srv); err != nil {
		log.Fatal(err)
	}
}
