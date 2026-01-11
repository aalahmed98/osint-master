package takeover

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type SubdomainInfo struct {
	Subdomain  string `json:"subdomain"`
	IP         string `json:"ip"`
	CertExpiry string `json:"cert_expiry"`
}

type TakeoverRisk struct {
	Subdomain   string `json:"subdomain"`
	CnameTarget string `json:"cname_target"`
	Service     string `json:"service"`
	Risk        string `json:"risk"`
}

type URLResult struct {
	MainDomain    string          `json:"main_domain"`
	Subdomains    []SubdomainInfo `json:"subdomains"`
	TakeoverRisks []TakeoverRisk  `json:"takeover_risks"`
	Errors        []string        `json:"errors"`
}

type ErrorResult struct {
	Error string `json:"error"`
}

func HandleTakeover(input string) {
	url, outputFile, err := parseURLArgs(input)

	if err != nil {
		fmt.Printf("%s\n", err)
		fmt.Println("Usage: -d <url> [-o output.txt]")
		return
	}

	executeURL(url, outputFile)
}

func parseURLArgs(input string) (string, string, error) {

	args := strings.Fields(input)

	var url string
	var outputFile string
	var foundURL bool

	for i := 0; i < len(args); i++ {
		if args[i] == "-d" {
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("error: -d requires a URL")
			}
			// Handle edge case: -d -o (invalid)
			if args[i+1] == "-o" {
				return "", "", fmt.Errorf("error: -d requires a URL")
			}
			url = args[i+1]
			foundURL = true
			i = i + 1
		} else if args[i] == "-o" {
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("error: -o requires a filename")
			}
			outputFile = args[i+1]
			i = i + 1
		}
	}

	if !foundURL {
		return "", "", fmt.Errorf("error: -d requires an url address")
	}
	return url, outputFile, nil
}

func executeURL(url string, outputFile string) {

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current working directory: %v\n", err)
		return
	}

	possiblePaths := []string{
		filepath.Join(cwd, "python", "takeover.py"),
		filepath.Join(cwd, "..", "python", "takeover.py"),
		filepath.Join(cwd, "..", "..", "python", "takeover.py"),
		"python/takeover.py",
	}

	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		possiblePaths = append(possiblePaths,
			filepath.Join(execDir, "python", "takeover.py"),
			filepath.Join(execDir, "..", "python", "takeover.py"),
			filepath.Join(execDir, "..", "..", "python", "takeover.py"),
		)
	}

	var scriptPath string
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			scriptPath = path
			break
		}
	}

	if scriptPath == "" {
		fmt.Printf("Error: Could not find python/takeover.py\n")
		fmt.Printf("Current working directory: %s\n", cwd)
		fmt.Printf("Searched in: %v\n", possiblePaths)
		return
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

	var cmdArgs []string
	cmdArgs = append(cmdArgs, scriptPath, url)

	cmd := exec.Command(pythonCmd, cmdArgs...)
	cmdOutput, err := cmd.Output()
	if err != nil {
		fmt.Printf("Error executing Python script: %v\n", err)
		if exitError, ok := err.(*exec.ExitError); ok {
			fmt.Printf("Python stderr: %s\n", string(exitError.Stderr))
		}
		return
	}

	var errorResult ErrorResult
	if err := json.Unmarshal(cmdOutput, &errorResult); err == nil && errorResult.Error != "" {
		fmt.Printf("Error from Python script: %s\n", errorResult.Error)
		return
	}

	var result URLResult
	if err := json.Unmarshal(cmdOutput, &result); err != nil {
		fmt.Printf("Error parsing JSON output: %v\n", err)
		fmt.Printf("Raw output: %s\n", string(cmdOutput))
		return
	}
	displayURLResults(result, outputFile)
}

func displayURLResults(result URLResult, outputFile string) {
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Main Domain: %s\n\n", result.MainDomain))

	output.WriteString(fmt.Sprintf("Subdomains found: %d\n", len(result.Subdomains)))
	for _, subdomain := range result.Subdomains {
		output.WriteString(fmt.Sprintf("  - %s (IP: %s)\n", subdomain.Subdomain, subdomain.IP))
		if subdomain.CertExpiry != "" {
			if subdomain.CertExpiry == "Not found" {
				output.WriteString(fmt.Sprintf("    SSL Certificate: %s\n", subdomain.CertExpiry))
			} else {
				output.WriteString(fmt.Sprintf("    SSL Certificate: Valid until %s\n", subdomain.CertExpiry))
			}
		}
	}

	if len(result.TakeoverRisks) > 0 {
		output.WriteString("\nPotential Subdomain Takeover Risks:\n")
		for _, risk := range result.TakeoverRisks {
			output.WriteString(fmt.Sprintf("  - Subdomain: %s\n", risk.Subdomain))
			output.WriteString(fmt.Sprintf("    %s\n", risk.Risk))
			if risk.Service != "" {
				output.WriteString(fmt.Sprintf("    Recommended Action: Remove or update the DNS record to prevent potential misuse\n"))
			}
		}
	}

	if outputFile != "" {
		output.WriteString(fmt.Sprintf("\nData saved in %s\n", outputFile))
	}

	fmt.Print(output.String())

	if outputFile != "" {
		err := os.WriteFile(outputFile, []byte(output.String()), 0644)
		if err != nil {
			fmt.Printf("Error saving to file: %v\n", err)
		}
	}
}
