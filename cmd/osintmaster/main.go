package main

import (
	"bufio"
	"fmt"
	"os"
	fname "osint/internal/fullname"
	uname "osint/internal/username"
	utils "osint/internal/utils"
	"strings"
)

func main() {
	fmt.Println("Welcome to OSINT-master")
	fmt.Println("Please choose the tool you would like to use")
	fmt.Println("for options, please enter --help")

	reader := bufio.NewReader(os.Stdin)

	for {
		var flag string

		fmt.Println("Enter command: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye!")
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
		}
	}
}
