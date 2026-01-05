# SCVM-CLI (Supply Chain Vulnerability Mapper)

![Go Version](https://img.shields.io/badge/go-%3E%3D1.20-blue)
![Platform](https://img.shields.io/badge/platform-windows%20%7C%20linux%20%7C%20macos-lightgrey)
![License](https://img.shields.io/badge/license-MIT-green)

**SCVM-CLI** is a terminal-based (CLI) *Universal Dependency Scanner* designed to detect vulnerabilities in application supply chains.

It scans project dependencies from both **GitHub Repositories** and **Local Directories**, matching them in *real-time* against the **OSV.dev** (Google's Open Source Vulnerabilities) database.

![SCVM Demo Screenshot](https://via.placeholder.com/800x400?text=Screenshot+SCVM+CLI+Running)
*(Replace this link with your actual screenshot)*

## 🚀 Key Features

* **Universal Scanning:** Supports scanning directly via GitHub URLs (`-url`) or local directories (`-path`).
* **Polyglot Support:** Automatically detects manifest files from various ecosystems:
    * 🐘 PHP (`composer.lock`)
    * 🟢 Node.js (`package.json`, `package-lock.json`, `yarn.lock`)
    * 🐹 Go (`go.mod`)
    * 🐍 Python (`requirements.txt`)
    * 🦀 Rust (`Cargo.lock`)
    * ☕ Java (`pom.xml`)
    * 💎 Ruby (`Gemfile.lock`)
* **Deep Hydration Logic:** Fetches full vulnerability details (Summary & Severity) accurately, ensuring no "UNKNOWN" data.
* **Remediation Advice:** Provides version fix suggestions (**Fixed In**) so users know the safe version for upgrades.
* **Smart Filtering:** Filter scan results based on severity levels (`LOW`, `MEDIUM`, `HIGH`, `CRITICAL`).
* **Ignore System:** Supports `.scvmignore` file to whitelist specific vulnerabilities (False Positives).
* **Flexible Reporting:** Export audit results to **JSON** (machine-readable) or **TXT** (human-readable report).
* **Interactive Mode:** User-friendly menu if executed without arguments.

## 📦 Installation

### Option 1: Download Binary (Recommended)
Download the latest `.exe` (Windows) or binary (Linux/Mac) from the [Releases](https://github.com/bkoli5787/scvm-cli/releases) page.

### Option 2: Build from Source
Ensure **Go 1.20+** is installed.

1.  Clone repository:
    ```bash
    git clone [https://github.com/bkoli5787/scvm-cli.git](https://github.com/bkoli5787/scvm-cli.git)
    cd scvm-cli
    ```
2.  Build the application:
    ```bash
    # For Windows
    go build -ldflags="-s -w" -o scvm.exe cmd/scvm/main.go

    # For Linux/Mac
    go build -ldflags="-s -w" -o scvm cmd/scvm/main.go
    ```

## 💻 Usage

### 1. Interactive Mode (Easiest)
Run the application without arguments and follow the on-screen instructions.
```bash
./scvm