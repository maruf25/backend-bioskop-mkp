package cmd

import (
	"flag"
	"fmt"
	"os"
)

type Command struct {
	Flag    *bool
	Execute func()
}

var commands []*Command

func Register(cmd *Command) {
	commands = append(commands, cmd)
}

func ParseFlags() {
	flag.Parse()
}

func HasAnyFlag() bool {
	for _, cmd := range commands {
		if *cmd.Flag {
			return true
		}
	}
	return false
}

func Run() {
	// Cek semua flag yang terdaftar
	for _, cmd := range commands {
		if *cmd.Flag {
			cmd.Execute()
		}
	}

	// Kalau tidak ada flag → jalankan server
	if !HasAnyFlag() {
		RunServer()
	} else {
		fmt.Println("Done!")
		os.Exit(0)
	}
}
