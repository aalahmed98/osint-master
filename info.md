# OSINTMaster – Language Responsibility Map (Go vs Python)

This document defines **which parts of the OSINTMaster project are implemented in Go and which are implemented in Python**, and **why**.  
The goal is to keep the architecture clean, auditable, and maintainable.

---

## High-Level Architecture

- **Go** is the **core engine**
  - CLI
  - Networking
  - DNS / SSL analysis
  - Concurrency
  - Output management
- **Python** is used **selectively** for OSINT data collection tasks where flexibility and ecosystem maturity matter most.

Communication between Go and Python **must be JSON-only**.

---

## Responsibilities by Language

## GO — Core Engine (Primary Language)

Go owns everything critical to correctness, performance, and auditability.

---

### 1. CLI & Input Handling (GO)
**Responsibilities**
- Parse CLI flags: `-n`, `-i`, `-u`, `-d`, `-o`
- Validate user input
- Decide which modules to run
- Handle errors and usage messages

**Why Go**
- Strong standard library for CLI tools
- Predictable, audit-friendly behavior
- Single compiled binary

---

### 2. Task Orchestration & Concurrency (GO)
**Responsibilities**
- Run multiple lookups in parallel
- Control timeouts and retries
- Coordinate results from different modules
- Spawn Python scripts when required

**Why Go**
- Goroutines + channels
- No async complexity
- Excellent performance for network-bound tasks

---

### 3. IP Address Intelligence (GO)
**Responsibilities**
- Geolocation lookup
- ISP / ASN identification
- Abuse or reputation database checks
- Historical IP metadata (via APIs)

**Why Go**
- Clean HTTP + JSON handling
- Easy rate limiting
- Structured result handling

---

### 4. Domain & Subdomain Enumeration (GO)
**Responsibilities**
- Subdomain enumeration
- DNS resolution (A, AAAA, CNAME)
- IP address mapping
- SSL certificate retrieval

**Why Go**
- Native DNS resolver
- Native TLS and X.509 handling
- Safe and precise networking control

---

### 5. Subdomain Takeover Detection (GO)
**Responsibilities**
- Identify dangling DNS records
- Detect cloud provider patterns (S3, Azure, GitHub Pages, etc.)
- Confirm unclaimed resources
- Generate remediation advice

**Why Go**
- Requires correctness and low-level network inspection
- Less error-prone than scripting
- Easier to justify during audit

---

### 6. Output Management & Reporting (GO)
**Responsibilities**
- Merge results from all modules
- Ensure consistent formatting
- Write results to text or JSON files
- Control final report structure

**Why Go**
- Strong typing ensures stable output
- Single source of truth
- Deterministic results

---

## PYTHON — Specialized OSINT Collectors

Python is used **only where it provides clear advantages**.

---

### 7. Username Enumeration (PYTHON)
**Responsibilities**
- Check username existence across platforms:
  - GitHub
  - Instagram
  - Twitter/X
  - Facebook
  - LinkedIn
- Extract public profile data:
  - Bio
  - Follower count
  - Activity status

**Why Python**
- Easier HTML parsing
- Faster adaptation to platform changes
- Mature OSINT-style tooling patterns

---

### 8. Full Name OSINT (Optional) (PYTHON)
**Responsibilities**
- Parse full name into components
- Perform directory lookups
- Discover public social profiles
- Handle messy, inconsistent data sources

**Why Python**
- Better for scraping and text parsing
- Less boilerplate for irregular data formats

---

## Go ↔ Python Communication Contract

**Strict Rule:**  
- Python scripts accept input via arguments or stdin
- Python scripts output **JSON only**
- Go parses and integrates the JSON into the final report

### Example Python Output
```json
{
  "platforms": {
    "github": { "found": true, "followers": 52 },
    "instagram": { "found": false }
  }
}



osintmaster/
├── README.md
├── LICENSE
├── go.mod
├── go.sum
│
├── cmd/
│   └── osintmaster/
│       └── main.go              # Entry point (CLI)
│
├── internal/
│   ├── cli/
│   │   ├── flags.go             # CLI flags & validation
│   │   └── help.go              # --help output
│   │
│   ├── orchestrator/
│   │   └── runner.go            # Task coordination & concurrency
│   │
│   ├── ipintel/
│   │   ├── ip.go                # IP lookup logic
│   │   └── providers.go         # External IP APIs
│   │
│   ├── domain/
│   │   ├── enum.go              # Subdomain enumeration
│   │   ├── dns.go               # DNS resolution (A, AAAA, CNAME)
│   │   └── ssl.go               # SSL certificate inspection
│   │
│   ├── takeover/
│   │   ├── detect.go            # Takeover detection logic
│   │   └── fingerprints.go      # Cloud provider fingerprints
│   │
│   ├── username/
│   │   ├── username.go          # Go wrapper for username lookup
│   │   └── python_runner.go     # Executes Python scripts
│   │
│   ├── fullname/
│   │   └── name.go              # Full-name parsing & handling
│   │
│   ├── output/
│   │   ├── formatter.go         # Text / JSON formatting
│   │   └── writer.go            # File writing
│   │
│   ├── models/
│   │   └── result.go            # Shared structs for results
│   │
│   └── utils/
│       ├── http.go              # HTTP helpers
│       ├── rate_limit.go        # Rate limiting
│       └── logger.go            # Logging
│
├── python/
│   ├── username_lookup.py       # Username enumeration (mini-Sherlock)
│   ├── name_lookup.py           # Full-name OSINT (optional)
│   ├── platforms.json           # Platform definitions
│   └── requirements.txt
│
├── data/
│   ├── subdomains.txt           # Optional wordlist
│   └── providers.json           # Cloud takeover fingerprints
│
├── docs/
│   ├── architecture.md          # Design explanation
│   ├── ethics.md                # Legal & ethical considerations
│   └── language-split.md        # Go vs Python responsibilities
│
└── examples/
    ├── result_ip.txt
    ├── result_user.txt
    └── result_domain.txt




- APIs used :
  - "https://api.github.com/users/"
  - "https://ip-api.com/"




  {
    "query": "8.8.8.1",
    "status": "success",
    "continent": "North America",
    "continentCode": "NA",
    "country": "United States",
    "countryCode": "US",
    "region": "CA",
    "regionName": "California",
    "city": "Mountain View",
    "district": "",
    "zip": "94043",
    "lat": 37.422,
    "lon": -122.085,
    "timezone": "America/Los_Angeles",
    "offset": -28800,
    "currency": "USD",
    "isp": "Google LLC",
    "org": "Level 3",
    "as": "AS15169 Google LLC",
    "asname": "GOOGLE",
    "mobile": false,
    "proxy": false,
    "hosting": true
}

$> osintmaster -i 8.8.8.8 -o result2.txt
ISP: Google LLC
City: Mountain View
Country: COUNTRY
ASN: 15169
Known Issues: No reported abuse
Data Saved in result2.txt