package system

import (
	"os"
	"os/user"
	"runtime"
	"time"
)

// Info represents system operational profile
type Info struct {
	Hostname     string    `json:"hostname"`
	Username     string    `json:"username"`
	OS           string    `json:"os"`
	Arch         string    `json:"arch"`
	Uptime       string    `json:"uptime"`
	Timestamp    time.Time `json:"timestamp"`
	ProcessID    int       `json:"process_id"`
	WorkingDir   string    `json:"working_dir"`
}

// Gather collects current system operational profile
func Gather() (*Info, error) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	currentUser, err := user.Current()
	username := "unknown"
	if err == nil {
		username = currentUser.Username
	}

	workingDir, err := os.Getwd()
	if err != nil {
		workingDir = "unknown"
	}

	info := &Info{
		Hostname:   hostname,
		Username:   username,
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		Uptime:     getUptime(),
		Timestamp:  time.Now(),
		ProcessID:  os.Getpid(),
		WorkingDir: workingDir,
	}

	return info, nil
}

// getUptime returns a formatted uptime string
// Note: This is a simplified version. For accurate system uptime,
// platform-specific implementations would be needed
func getUptime() string {
	// This represents process uptime, not system uptime
	// For production use, implement platform-specific system uptime retrieval
	return time.Since(startTime).Round(time.Second).String()
}

var startTime = time.Now()
