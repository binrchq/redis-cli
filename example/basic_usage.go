package main

import (
	"fmt"
	"log"
	"os"

	rediscli "binrc.com/dbcli/redis-cli"
)

type Terminal struct {
	*os.File
}

func (t *Terminal) Read(p []byte) (n int, error) {
	return os.Stdin.Read(p)
}

func (t *Terminal) Write(p []byte) (n int, error) {
	return os.Stdout.Write(p)
}

func main() {
	term := &Terminal{os.Stdout}

	cli := rediscli.NewCLI(
		term,
		"localhost", // host
		6379,        // port
		"",          // password (empty if no auth)
	)

	if err := cli.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer cli.Close()

	fmt.Println("Connected to Redis!")

	if err := cli.Start(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}


