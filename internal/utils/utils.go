package utils

import (
	"fmt"
)

// PrintHelp displays the options for osint-master
func PrintHelp() {
	fmt.Println("OPTIONS:")
	fmt.Println("    -n  \"Full Name\"        Search information by full name")
	fmt.Println("    -i  \"IP Address\"       Search information by IP address")
	fmt.Println("    -u  \"Username\"         Search information by username")
	fmt.Println("    -d  \"Domain\"           Enumerate subdomains and check for takeover risks")
	fmt.Println("    -o  \"FileName\"         File name to save output")
}
