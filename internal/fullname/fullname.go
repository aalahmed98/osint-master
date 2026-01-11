package fname

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type NameInfo struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Formatted string `json:"formatted,omitempty"`
}

type NameLookupResult struct {
	FullName       NameInfo `json:"full_name"`
	PhoneNumbers   []string `json:"phone_numbers"`
	Addresses      []string `json:"addresses"`
	SocialProfiles []string `json:"social_profiles"`
	Errors         []string `json:"errors"`
}

type ErrorResult struct {
	Error string `json:"error"`
}

func HandleFname(input string) {
	args, err := parseFnameArgs(input)
	if err != nil {
		fmt.Printf("%s\n", err)
		fmt.Println("Usage: -n <First name> <Last name> [-o output.txt]")
		return
	}
	executeFname(args)
}

func parseFnameArgs(input string) (*NameInfo, error) {
	args := strings.Fields(input)

	var firstName string
	var lastName string
	var foundFname bool
	var foundLname bool

	for i := 0; i < len(args); i++ {
		if args[i] == "-n" {
			if i+1 >= len(args) || i+2 >= len(args) {
				return nil, fmt.Errorf("error: -n requires first and last name")
			}
			firstName = args[i+1]
			lastName = args[i+2]
			foundFname = true
			foundLname = true
			i = i + 2
		}
	}

	if !foundFname || !foundLname {
		return nil, fmt.Errorf("error: -n requires first and last name")
	}

	return &NameInfo{FirstName: firstName, LastName: lastName}, nil
}

func executeFname(nameInfo *NameInfo) {
	execPath, err := os.Executable()
	if err != nil {
		fmt.Printf("Error getting executable path: %v\n", err)
		return
	}

	execDir := filepath.Dir(execPath)
	possiblePaths := []string{
		filepath.Join(execDir, "python", "name_lookup.py"),
		filepath.Join(execDir, "..", "python", "name_lookup.py"),
		filepath.Join(execDir, "..", "..", "python", "name_lookup.py"),
		"python/name_lookup.py",
	}

	var scriptPath string
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			scriptPath = path
			break
		}
	}

	if scriptPath == "" {
		cwd, _ := os.Getwd()
		scriptPath = filepath.Join(cwd, "python", "name_lookup.py")
		if _, err := os.Stat(scriptPath); err != nil {
			fmt.Printf("Error: Could not find python/name_lookup.py\n")
			fmt.Printf("Searched in: %v\n", possiblePaths)
			return
		}
	}

	var pythonCmd string
	candidates := []string{"python3", "python", "py"}
	for _, candidate := range candidates {
		if path, err := exec.LookPath(candidate); err == nil {
			testCmd := exec.Command(path, "--version")
			if err := testCmd.Run(); err == nil {
				pythonCmd = candidate
				break
			}
		}
	}

	if pythonCmd == "" {
		fmt.Printf("Error: Python not found or not working properly.\n")
		fmt.Printf("Please install Python from https://www.python.org/downloads/\n")
		fmt.Printf("Note: If you see a Microsoft Store prompt, Python is not installed.\n")
		return
	}

	cmd := exec.Command(pythonCmd, scriptPath, nameInfo.FirstName, nameInfo.LastName)
	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("Error executing Python script: %v\n", err)
		if exitError, ok := err.(*exec.ExitError); ok {
			fmt.Printf("Python stderr: %s\n", string(exitError.Stderr))
		}
		return
	}

	var result NameLookupResult
	var errorResult ErrorResult

	if err := json.Unmarshal(output, &result); err != nil {
		if err2 := json.Unmarshal(output, &errorResult); err2 != nil {
			fmt.Printf("Error parsing JSON output: %v\n", err)
			fmt.Printf("Raw output: %s\n", string(output))
			return
		} else {
			fmt.Printf("Error from Python script: %s\n", errorResult.Error)
			return
		}
	}

	fmt.Println("\n=== Full Name OSINT Results ===")
	fmt.Printf("Name: %s %s\n", result.FullName.FirstName, result.FullName.LastName)
	if result.FullName.Formatted != "" {
		fmt.Printf("Formatted: %s\n", result.FullName.Formatted)
	}

	if len(result.PhoneNumbers) > 0 {
		fmt.Println("\nPhone Numbers:")
		for _, phone := range result.PhoneNumbers {
			fmt.Printf("  - %s\n", phone)
		}
	}

	if len(result.Addresses) > 0 {
		fmt.Println("\nAddresses:")
		for _, addr := range result.Addresses {
			fmt.Printf("  - %s\n", addr)
		}
	}

	if len(result.SocialProfiles) > 0 {
		fmt.Println("\nSocial Profiles:")
		for _, profile := range result.SocialProfiles {
			fmt.Printf("  - %s\n", profile)
		}
	}

	if len(result.Errors) > 0 {
		fmt.Println("\nErrors:")
		for _, errMsg := range result.Errors {
			fmt.Printf("  - %s\n", errMsg)
		}
	}

	if len(result.PhoneNumbers) == 0 && len(result.Addresses) == 0 && len(result.SocialProfiles) == 0 {
		fmt.Println("\nNo results found.")
	}

	fmt.Println("===============================")
}
