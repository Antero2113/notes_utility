package app

import (
	"flag"
	"notes_utility/internal/client"
	"notes_utility/internal/local"
	"notes_utility/internal/server"
)

func Run() {
	mode := flag.String("mode", "client", "")
	addr := flag.String("addr", ":50051", "")
	db := flag.String("db", "notes.db", "")

	flag.Parse()

	args := flag.Args()

	if *mode == "server" {
		server.Run(*addr, *db)
		return
	}

	if *mode == "local" {
		l := local.New("notes.json")

		if len(args) > 0 && args[0] == "add" {
			l.Add(args[1], "")
		}

		if len(args) > 0 && args[0] == "list" {
			l.List()
		}

		return
	}

	c := client.New(*addr)
	defer c.Close()

	if len(args) > 0 && args[0] == "add" {
		c.Add(args[1], "")
	}

	if len(args) > 0 && args[0] == "list" {
		c.List("")
	}
}