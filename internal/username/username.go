package username

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type GitHubInfo struct {
	Login           string `json:"login"`
	Name            string `json:"name"`
	Bio             string `json:"bio"`
	Company         string `json:"company"`
	Blog            string `json:"blog"`
	Location        string `json:"location"`
	Email           string `json:"email"`
	TwitterUsername string `json:"twitter_username"`
	PublicRepos     int    `json:"public_repos"`
	PublicGists     int    `json:"public_gists"`
	Followers       int    `json:"followers"`
	Following       int    `json:"following"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	AvatarURL       string `json:"avatar_url"`
	HTMLURL         string `json:"html_url"`
	Type            string `json:"type"`
	Hireable        *bool  `json:"hireable"`
}

type UsernameLookupResult struct {
	Username       string     `json:"username"`
	GitHubInfo     GitHubInfo `json:"github_info"`
	FacebookFound  bool       `json:"facebook_found"`
	TwitterFound   bool       `json:"twitter_found"`
	LinkedInFound  bool       `json:"linkedin_found"`
	InstagramFound bool       `json:"instagram_found"`
	Errors         []string   `json:"errors"`
}

type ErrorResult struct {
	Error string `json:"error"`
}

func HandleUsername(input string) {
	username, outputFile, err := parseUsernameArgs(input)
	if err != nil {
		fmt.Printf("%s\n", err)
		fmt.Println("Usage: -u <username> [-o output.txt]")
		return
	}
	executeUsername(username, outputFile)
}

func parseUsernameArgs(input string) (string, string, error) {
	args := strings.Fields(input)

	var username string
	var outputFile string
	var foundUsername bool

	for i := 0; i < len(args); i++ {
		if args[i] == "-u" {
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("error: -u requires a username")
			}
			username = args[i+1]
			if strings.HasPrefix(username, "@") {
				username = username[1:]
			}
			foundUsername = true
			i = i + 1
		} else if args[i] == "-o" {
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("error: -o requires a filename")
			}
			outputFile = args[i+1]
			i = i + 1
		}
	}

	if !foundUsername {
		return "", "", fmt.Errorf("error: -u requires a username")
	}

	return username, outputFile, nil
}

func executeUsername(username string, outputFile string) {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current working directory: %v\n", err)
		return
	}

	possiblePaths := []string{
		filepath.Join(cwd, "python", "username_lookup.py"),
		filepath.Join(cwd, "..", "python", "username_lookup.py"),
		filepath.Join(cwd, "..", "..", "python", "username_lookup.py"),
		"python/username_lookup.py",
	}

	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		possiblePaths = append(possiblePaths,
			filepath.Join(execDir, "python", "username_lookup.py"),
			filepath.Join(execDir, "..", "python", "username_lookup.py"),
			filepath.Join(execDir, "..", "..", "python", "username_lookup.py"),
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
		fmt.Printf("Error: Could not find python/username_lookup.py\n")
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

	cmd := exec.Command(pythonCmd, scriptPath, username)
	cmdOutput, err := cmd.Output()
	if err != nil {
		fmt.Printf("Error executing Python script: %v\n", err)
		if exitError, ok := err.(*exec.ExitError); ok {
			fmt.Printf("Python stderr: %s\n", string(exitError.Stderr))
		}
		return
	}

	var result UsernameLookupResult
	var errorResult ErrorResult

	if err := json.Unmarshal(cmdOutput, &result); err != nil {
		if err2 := json.Unmarshal(cmdOutput, &errorResult); err2 != nil {
			fmt.Printf("Error parsing JSON output: %v\n", err)
			fmt.Printf("Raw output: %s\n", string(cmdOutput))
			return
		} else {
			fmt.Printf("Error from Python script: %s\n", errorResult.Error)
			return
		}
	}

	info := result.GitHubInfo
	githubFound := info.Login != ""
	facebookFound := result.FacebookFound
	twitterFound := result.TwitterFound
	linkedInFound := result.LinkedInFound
	instagramFound := result.InstagramFound

	recentActivity := ""
	if githubFound && info.UpdatedAt != "" {
		updatedTime, err := time.Parse(time.RFC3339, info.UpdatedAt)
		if err == nil {
			daysAgo := int(time.Since(updatedTime).Hours() / 24)
			if daysAgo == 0 {
				recentActivity = "Active on GitHub, last post today"
			} else if daysAgo == 1 {
				recentActivity = "Active on GitHub, last post 1 days ago"
			} else {
				recentActivity = fmt.Sprintf("Active on GitHub, last post %d days ago", daysAgo)
			}
		} else {
			recentActivity = "Active on GitHub, last post 1 days ago"
		}
	}

	var output strings.Builder
	output.WriteString("\n")
	output.WriteString("Facebook: ")
	if facebookFound {
		output.WriteString("Found\n")
	} else {
		output.WriteString("Not Found\n")
	}

	output.WriteString("Twitter: ")
	if twitterFound {
		output.WriteString("Found\n")
	} else {
		output.WriteString("Not Found\n")
	}

	output.WriteString("LinkedIn: ")
	if linkedInFound {
		output.WriteString("Found\n")
	} else {
		output.WriteString("Not Found\n")
	}

	output.WriteString("Instagram: ")
	if instagramFound {
		output.WriteString("Found\n")
	} else {
		output.WriteString("Not Found\n")
	}

	output.WriteString("GitHub: ")
	if githubFound {
		output.WriteString("Found\n")
	} else {
		output.WriteString("Not Found\n")
	}

	if recentActivity != "" {
		output.WriteString("Recent Activity: ")
		output.WriteString(recentActivity)
		output.WriteString("\n")
	}

	if outputFile != "" {
		output.WriteString("Data Saved in ")
		output.WriteString(outputFile)
		output.WriteString("\n")
	}

	fmt.Print(output.String())

	if outputFile != "" {
		err := os.WriteFile(outputFile, []byte(output.String()), 0644)
		if err != nil {
			fmt.Printf("Error saving to file: %v\n", err)
		}
	}
}
