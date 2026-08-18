# Development Setup

Run the setup script from the repo root to install all development dependencies:

```bash
bash scripts/setup.sh
```

The script is safe to run multiple times — each step checks whether the tool is already installed before doing anything.

---

## What the script does

### 1. Homebrew

[Homebrew](https://brew.sh) is the macOS package manager used to install everything else in this project.

The script checks whether the `brew` command is available. If not, it downloads and runs the official Homebrew installer. If Homebrew is already present it skips this step.

### 2. Go

[Go](https://go.dev) is the language the API is written in. The script installs it via `brew install go`.

If Go is already installed via Homebrew the step is skipped. To verify Go is available after setup:

```bash
go version
```
