# OSINT-Master 

A command-line Open Source Intelligence (OSINT) toolkit for gathering publicly available information. The project combines a **Go** core for CLI, networking, and orchestration with **Python** scripts for platform-specific lookups.

---

## ⚠️ Disclaimer

**This project is for educational purposes only.**

- OSINT-Master is intended to teach OSINT concepts, tooling, and responsible use of public data.
- **Do not use this software for harassment, stalking, unauthorized access, or any illegal or unethical activity.**
- Users are solely responsible for complying with applicable laws, terms of service of third-party platforms, and ethical guidelines.
- The authors and contributors assume no liability for misuse of this software.

Use this tool only on targets you are authorized to research (e.g., your own accounts, authorized pentests, or with explicit consent).

---

## Features

| Command | Description |
|--------|-------------|
| **`-n`** | Search by **full name** (first + last) — finds public profiles and related data |
| **`-u`** | Search by **username** — checks GitHub, Instagram, Twitter/X, Facebook, LinkedIn |
| **`-i`** | Search by **IP address** — geolocation, ISP, ASN; use `-all` for full details |
| **`-d`** | **Domain** subdomain enumeration and subdomain takeover risk checks |
| **`-o`** | Optional **output file** to save results (e.g. `-o result.txt`) |

---

## Requirements

- **Go** 1.24+ (core CLI and IP/domain/takeover logic)
- **Python 3** with dependencies in `python/requirements.txt` (username and full-name lookups)

### Python dependencies

```bash
cd python
pip install -r requirements.txt
```

---

## Installation

1. Clone the repository:
   ```bash
   git clone <repo-url>
   cd osint-master
   ```

2. Install Python dependencies (for username and name lookups):
   ```bash
   pip install -r python/requirements.txt
   ```

3. Build the Go binary:
   ```bash
   go build -o osintmaster ./cmd/osintmaster
   ```

4. Run the tool:
   ```bash
   ./osintmaster
   ```
   On Windows: `osintmaster.exe`

---

## Usage

Start the interactive CLI, then enter commands at the prompt:

```
Welcome to OSINT-master
Please choose the tool you would like to use
for options, please enter --help

Enter command: --help
```

### Options (from `--help`)

- **`-n "Full Name"`** — Search information by full name  
- **`-i <IP Address>`** — Search information by IP address  
- **`-i <IP Address> -all`** — Search and display all information by IP address  
- **`-u "Username"`** — Search information by username  
- **`-d "Domain"** — Enumerate subdomains and check for takeover risks  
- **`-o "FileName"`** — File name to save output  

### Examples

```text
-i 8.8.8.8
-i 8.8.8.8 -all
-i 8.8.8.8 -all -o result.txt
-n "John Doe" -o names.txt
-u johndoe -o user.txt
-d example.com -o domains.txt
```

Type `exit` or `quit` to leave the program.

---

## Project structure

```text
osint-master/
├── cmd/osintmaster/     # CLI entry point (main.go)
├── internal/
│   ├── fullname/        # Full-name lookup (orchestrates Python)
│   ├── ip/              # IP geolocation & enrichment
│   ├── takeover/        # Subdomain enumeration & takeover detection
│   ├── username/        # Username lookup (GitHub API + Python)
│   └── utils/           # Help text and shared utilities
├── python/
│   ├── name_lookup.py   # Full-name OSINT script
│   ├── username_lookup.py
│   ├── takeover.py
│   ├── ip_lookup.py
│   └── requirements.txt
├── go.mod
└── README.md
```

---

## Data sources (examples)

- **IP:** ip-api.com  
- **Usernames:** GitHub API, plus Python-based checks for other platforms  
- **Subdomains:** crt.sh and related sources  

See `info.md` for architecture details and the Go vs Python responsibility split.

---

## License

See the repository for license information. Use only in accordance with the law and the disclaimer above.
