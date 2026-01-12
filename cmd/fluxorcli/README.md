# Fluxor CLI

Command-line tool for creating and managing Fluxor applications (PM2-like process manager).

## Installation

Build from source:
```bash
go build -o bin/fluxorcli ./cmd/fluxorcli
```

Or install globally:
```bash
go install ./cmd/fluxorcli
```

## Usage

### Create a new application

```bash
fluxorcli new myapp
```

This will create a new Fluxor application with:
- `main.go` - Application entry point with API verticle
- `config.json` - Configuration file
- `go.mod` - Go module file
- `README.md` - Documentation

### Process Management (PM2-like)

Fluxor CLI includes PM2-like process management capabilities:

#### Start an application

Start an application in the background (daemon mode):

```bash
# Start from current directory
fluxorcli start myapp

# Start from specific directory
fluxorcli start myapp /path/to/app
```

The application will run in the background and logs will be saved to `~/.fluxorcli/myapp.log`.

#### List all applications

```bash
fluxorcli list
# or
fluxorcli ls
```

Shows all managed applications with their status, PID, and working directory.

#### Stop an application

```bash
fluxorcli stop myapp
```

Stops a running application gracefully.

#### Restart an application

```bash
fluxorcli restart myapp
```

Restarts an application (stops and starts again).

#### View logs

```bash
# Show all logs
fluxorcli logs myapp

# Show last 100 lines
fluxorcli logs myapp --lines 100
```

#### Check status

```bash
fluxorcli status myapp
```

Shows detailed information about an application including:
- Status (online/stopped/error)
- PID
- Working directory
- Command
- Restart count
- Log file locations

#### Delete an application

```bash
fluxorcli delete myapp
# or
fluxorcli del myapp
# or
fluxorcli rm myapp
```

Removes an application from the process list (stops it first if running).

### Show version

```bash
fluxorcli version
```

## Complete Workflow Example

1. Create a new application:
   ```bash
   fluxorcli new myapp
   cd myapp
   go mod tidy
   ```

2. Start the application:
   ```bash
   fluxorcli start myapp .
   ```

3. Check status:
   ```bash
   fluxorcli status myapp
   ```

4. View logs:
   ```bash
   fluxorcli logs myapp
   ```

5. List all applications:
   ```bash
   fluxorcli list
   ```

6. Stop the application:
   ```bash
   fluxorcli stop myapp
   ```

## Data Storage

Process information is stored in `~/.fluxorcli/`:
- `processes.json` - Process metadata
- `*.log` - Application logs
- `*.error.log` - Error logs

## Features

- ✅ Background process management (daemon mode)
- ✅ Process monitoring and auto-cleanup
- ✅ Log file management
- ✅ Process status tracking
- ✅ Restart functionality
- ✅ Multiple application management

