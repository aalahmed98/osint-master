package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	fname "osint/internal/fullname"
	"osint/internal/ip"
	takeover "osint/internal/takeover"
	uname "osint/internal/username"
	utils "osint/internal/utils"
	"strings"
	"syscall"
)

func main() {
	fmt.Println("Welcome to OSINT-master")
	fmt.Println("Please choose the tool you would like to use")
	fmt.Println("for options, please enter --help")

	// Handle Ctrl+C gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nGoodbye! Thanks for using OSINT-master!")
		os.Exit(0)
	}()

	reader := bufio.NewReader(os.Stdin)

	for {
		var flag string

		fmt.Print("Enter command: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("\nGoodbye! Thanks for using OSINT-master!")
			break
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye! Thanks for using OSINT-master!")
			break
		}

		flagExtract := strings.Fields(input)
		if len(flagExtract) == 0 {
			continue
		}
		flag = flagExtract[0]

		if flag == "-help" || flag == "--help" {
			utils.PrintHelp()
		} else if flag == "-n" {
			fname.HandleFname(input)
		} else if flag == "-u" {
			uname.HandleUsername(input)
		} else if flag == "-i" {
			ip.HandleIP(input)
		} else if flag == "-d" {
			takeover.HandleTakeover(input)
		}
	}
}
