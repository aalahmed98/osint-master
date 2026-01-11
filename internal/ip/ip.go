package ip

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type IPAPIResponse struct {
	Status  string `json:"status"`
	Country string `json:"country"`
	City    string `json:"city"`
	ISP     string `json:"isp"`
	AS      string `json:"as"`
}

type IPResult struct {
	IP               string   `json:"IP"`
	ISPFound         string   `json:"ISP_found"`
	CityFound        string   `json:"City_found"`
	CountryFound     string   `json:"Country_found"`
	ASNFound         string   `json:"ASN_found"`
	KnownIssuesFound string   `json:"Known_Issues_found"`
	Errors           []string `json:"errors"`
}

type IPFullResult struct {
	Query         string   `json:"query"`
	Status        string   `json:"status"`
	Continent     string   `json:"continent"`
	ContinentCode string   `json:"continentCode"`
	Country       string   `json:"country"`
	CountryCode   string   `json:"countryCode"`
	Region        string   `json:"region"`
	RegionName    string   `json:"regionName"`
	City          string   `json:"city"`
	District      string   `json:"district"`
	Zip           string   `json:"zip"`
	Lat           float64  `json:"lat"`
	Lon           float64  `json:"lon"`
	Timezone      string   `json:"timezone"`
	Offset        int      `json:"offset"`
	Currency      string   `json:"currency"`
	ISP           string   `json:"isp"`
	Org           string   `json:"org"`
	AS            string   `json:"as"`
	ASName        string   `json:"asname"`
	Mobile        bool     `json:"mobile"`
	Proxy         bool     `json:"proxy"`
	Hosting       bool     `json:"hosting"`
	Errors        []string `json:"errors"`
}

type ErrorResult struct {
	Error string `json:"error"`
}

func HandleIP(input string) {
	ip, outputFile, showAll, err := parseIPArgs(input)

	if err != nil {
		fmt.Printf("%s\n", err)
		fmt.Println("Usage: -i <ip> [-all] [-o output.txt]")
		return
	}

	executeIP(ip, outputFile, showAll)
}

func parseIPArgs(input string) (string, string, bool, error) {

	args := strings.Fields(input)

	var ip string
	var outputFile string
	var showAll bool
	var foundIP bool

	for i := 0; i < len(args); i++ {
		if args[i] == "-i" {
			if i+1 >= len(args) {
				return "", "", false, fmt.Errorf("error: -i requires an IP address")
			}
			// Handle -i -all <ip> format
			if args[i+1] == "-all" {
				if i+2 >= len(args) {
					return "", "", false, fmt.Errorf("error: -i -all requires an IP address")
				}
				ip = args[i+2]
				showAll = true
				foundIP = true
				i = i + 2
			} else if args[i+1] == "-o" {
				return "", "", false, fmt.Errorf("error: -i requires an IP address")
			} else {
				// Handle -i <ip> format
				ip = args[i+1]
				foundIP = true
				i = i + 1
			}
		} else if args[i] == "-all" {
			showAll = true
		} else if args[i] == "-o" {
			if i+1 >= len(args) {
				return "", "", false, fmt.Errorf("error: -o requires a filename")
			}
			outputFile = args[i+1]
			i = i + 1
		}
	}

	if !foundIP {
		return "", "", false, fmt.Errorf("error: -i requires an IP address")
	}

	return ip, outputFile, showAll, nil
}

func executeIP(ip string, outputFile string, showAll bool) {

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current working directory: %v\n", err)
		return
	}

	possiblePaths := []string{
		filepath.Join(cwd, "python", "ip_lookup.py"),
		filepath.Join(cwd, "..", "python", "ip_lookup.py"),
		filepath.Join(cwd, "..", "..", "python", "ip_lookup.py"),
		"python/ip_lookup.py",
	}

	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		possiblePaths = append(possiblePaths,
			filepath.Join(execDir, "python", "ip_lookup.py"),
			filepath.Join(execDir, "..", "python", "ip_lookup.py"),
			filepath.Join(execDir, "..", "..", "python", "ip_lookup.py"),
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
		fmt.Printf("Error: Could not find python/ip_lookup.py\n")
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
	cmdArgs = append(cmdArgs, scriptPath, ip)
	if showAll {
		cmdArgs = append(cmdArgs, "--all")
	}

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

	if showAll {
		var fullResult IPFullResult
		if err := json.Unmarshal(cmdOutput, &fullResult); err != nil {
			fmt.Printf("Error parsing JSON output: %v\n", err)
			fmt.Printf("Raw output: %s\n", string(cmdOutput))
			return
		}
		displayIPFullResults(fullResult, outputFile)
	} else {
		var result IPResult
		if err := json.Unmarshal(cmdOutput, &result); err != nil {
			fmt.Printf("Error parsing JSON output: %v\n", err)
			fmt.Printf("Raw output: %s\n", string(cmdOutput))
			return
		}
		displayIPResults(result, outputFile)
	}
}

func displayIPResults(result IPResult, outputFile string) {
	var output strings.Builder
	output.WriteString("\n")
	output.WriteString("=== IP Lookup Results ===\n")
	output.WriteString(fmt.Sprintf("IP: %s\n", result.IP))

	if result.ISPFound != "" {
		output.WriteString(fmt.Sprintf("ISP: %s\n", result.ISPFound))
	}

	if result.CityFound != "" {
		output.WriteString(fmt.Sprintf("City: %s\n", result.CityFound))
	}

	if result.CountryFound != "" {
		output.WriteString(fmt.Sprintf("Country: %s\n", result.CountryFound))
	}

	if result.ASNFound != "" {
		output.WriteString(fmt.Sprintf("ASN: %s\n", result.ASNFound))
	}

	if result.KnownIssuesFound != "" && result.KnownIssuesFound != "None" {
		output.WriteString(fmt.Sprintf("Known Issues: %s\n", result.KnownIssuesFound))
	}

	if len(result.Errors) > 0 {
		output.WriteString("\nErrors:\n")
		for _, errMsg := range result.Errors {
			output.WriteString(fmt.Sprintf("  - %s\n", errMsg))
		}
	}

	if outputFile != "" {
		output.WriteString(fmt.Sprintf("\nData saved to: %s\n", outputFile))
	}

	fmt.Print(output.String())

	if outputFile != "" {
		err := os.WriteFile(outputFile, []byte(output.String()), 0644)
		if err != nil {
			fmt.Printf("Error saving to file: %v\n", err)
		}
	}
}

func displayIPFullResults(result IPFullResult, outputFile string) {
	var output strings.Builder
	output.WriteString("\n")
	output.WriteString("=== IP Lookup Results (Full) ===\n")
	output.WriteString(fmt.Sprintf("Query: %s\n", result.Query))
	output.WriteString(fmt.Sprintf("Status: %s\n", result.Status))

	if result.Continent != "" {
		output.WriteString(fmt.Sprintf("Continent: %s (%s)\n", result.Continent, result.ContinentCode))
	}

	if result.Country != "" {
		output.WriteString(fmt.Sprintf("Country: %s (%s)\n", result.Country, result.CountryCode))
	}

	if result.RegionName != "" {
		output.WriteString(fmt.Sprintf("Region: %s (%s)\n", result.RegionName, result.Region))
	}

	if result.City != "" {
		output.WriteString(fmt.Sprintf("City: %s\n", result.City))
	}

	if result.District != "" {
		output.WriteString(fmt.Sprintf("District: %s\n", result.District))
	}

	if result.Zip != "" {
		output.WriteString(fmt.Sprintf("ZIP Code: %s\n", result.Zip))
	}

	if result.Lat != 0.0 || result.Lon != 0.0 {
		output.WriteString(fmt.Sprintf("Coordinates: %.6f, %.6f\n", result.Lat, result.Lon))
	}

	if result.Timezone != "" {
		output.WriteString(fmt.Sprintf("Timezone: %s (UTC%d)\n", result.Timezone, result.Offset/3600))
	}

	if result.Currency != "" {
		output.WriteString(fmt.Sprintf("Currency: %s\n", result.Currency))
	}

	if result.ISP != "" {
		output.WriteString(fmt.Sprintf("ISP: %s\n", result.ISP))
	}

	if result.Org != "" {
		output.WriteString(fmt.Sprintf("Organization: %s\n", result.Org))
	}

	if result.AS != "" {
		output.WriteString(fmt.Sprintf("ASN: %s\n", result.AS))
	}

	if result.ASName != "" {
		output.WriteString(fmt.Sprintf("AS Name: %s\n", result.ASName))
	}

	output.WriteString(fmt.Sprintf("Mobile: %v\n", result.Mobile))
	output.WriteString(fmt.Sprintf("Proxy: %v\n", result.Proxy))
	output.WriteString(fmt.Sprintf("Hosting: %v\n", result.Hosting))

	if len(result.Errors) > 0 {
		output.WriteString("\nErrors:\n")
		for _, errMsg := range result.Errors {
			output.WriteString(fmt.Sprintf("  - %s\n", errMsg))
		}
	}

	if outputFile != "" {
		output.WriteString(fmt.Sprintf("\nData saved to: %s\n", outputFile))
	}

	fmt.Print(output.String())

	if outputFile != "" {
		err := os.WriteFile(outputFile, []byte(output.String()), 0644)
		if err != nil {
			fmt.Printf("Error saving to file: %v\n", err)
		}
	}
}
