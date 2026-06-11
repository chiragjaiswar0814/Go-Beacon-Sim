package main

import (
	"bytes"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"go-beacon-sim/internal/jitter"
	"go-beacon-sim/internal/marshal"
	"go-beacon-sim/internal/profile"

	"github.com/google/uuid"
)

type Config struct {
	C2URL          string
	BaseInterval   time.Duration
	JitterPct      float64
	ProfileType    string
	SkipTLSVerify  bool
}

type Beacon struct {
	id             string
	config         *Config
	jitterEngine   *jitter.Engine
	trafficProfile *profile.TrafficProfile
	httpClient     *http.Client
	taskResults    []marshal.TaskResult
}

func main() {
	// Parse command-line flags
	c2URL := flag.String("url", "https://localhost:8443/beacon", "C2 server URL")
	interval := flag.Duration("interval", 60*time.Second, "Base polling interval")
	jitterPct := flag.Float64("jitter", 0.3, "Jitter percentage (0.0-1.0)")
	profileType := flag.String("profile", "browser", "Traffic profile type (browser/apache)")
	skipTLS := flag.Bool("skip-tls-verify", true, "Skip TLS certificate verification")
	flag.Parse()

	config := &Config{
		C2URL:         *c2URL,
		BaseInterval:  *interval,
		JitterPct:     *jitterPct,
		ProfileType:   *profileType,
		SkipTLSVerify: *skipTLS,
	}

	beacon := NewBeacon(config)
	
	log.Printf("[+] Beacon initialized: %s", beacon.id)
	log.Printf("[+] Target: %s", config.C2URL)
	log.Printf("[+] Base interval: %s (jitter: %.0f%%)", config.BaseInterval, config.JitterPct*100)
	log.Printf("[+] Profile: %s", config.ProfileType)
	
	beacon.Run()
}

func NewBeacon(config *Config) *Beacon {
	beaconID := uuid.New().String()
	
	// Initialize jitter engine
	jitterEngine := jitter.NewEngine(config.BaseInterval, config.JitterPct)
	
	// Select traffic profile
	var trafficProfile *profile.TrafficProfile
	switch config.ProfileType {
	case "apache":
		trafficProfile = profile.ApacheProfile()
	default:
		trafficProfile = profile.DefaultProfile()
	}
	
	// Configure HTTP client
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: config.SkipTLSVerify,
			},
		},
	}
	
	return &Beacon{
		id:             beaconID,
		config:         config,
		jitterEngine:   jitterEngine,
		trafficProfile: trafficProfile,
		httpClient:     httpClient,
		taskResults:    make([]marshal.TaskResult, 0),
	}
}

func (b *Beacon) Run() {
	for {
		log.Printf("[*] Initiating check-in...")
		
		// Perform check-in
		response, err := b.CheckIn()
		if err != nil {
			log.Printf("[!] Check-in failed: %v", err)
		} else {
			log.Printf("[+] Check-in successful")
			
			// Process commands
			if len(response.Commands) > 0 {
				log.Printf("[+] Received %d command(s)", len(response.Commands))
				b.ProcessCommands(response.Commands)
			}
			
			// Update sleep interval if specified
			if response.Sleep > 0 {
				newInterval := time.Duration(response.Sleep) * time.Second
				log.Printf("[*] Updating interval to %s", newInterval)
				b.jitterEngine.SetBaseInterval(newInterval)
			}
		}
		
		// Sleep with jitter
		nextInterval := b.jitterEngine.NextInterval()
		log.Printf("[*] Sleeping for %s", nextInterval)
		time.Sleep(nextInterval)
	}
}

func (b *Beacon) CheckIn() (*marshal.Response, error) {
	// Create check-in payload
	checkIn, err := marshal.NewCheckIn(b.id, "active", b.taskResults)
	if err != nil {
		return nil, fmt.Errorf("failed to create check-in: %w", err)
	}
	
	// Marshal to JSON
	payload, err := marshal.MarshalCheckIn(checkIn)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal check-in: %w", err)
	}
	
	// Create HTTP request
	req, err := http.NewRequest("POST", b.config.C2URL, bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Apply traffic profile
	b.trafficProfile.ApplyToRequest(req)
	
	// Add encoded metadata to custom header
	b.trafficProfile.AddMetadataToRequest(req, b.id)
	
	// Set content type
	req.Header.Set("Content-Type", "application/json")
	
	// Send request
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	
	// Unmarshal response
	response, err := marshal.UnmarshalResponse(body)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	// Clear task results after successful check-in
	b.taskResults = make([]marshal.TaskResult, 0)
	
	return response, nil
}

func (b *Beacon) ProcessCommands(commands []marshal.Command) {
	for _, cmd := range commands {
		log.Printf("[*] Processing command: %s (type: %s)", cmd.TaskID, cmd.Type)
		
		result := b.ExecuteCommand(cmd)
		b.taskResults = append(b.taskResults, result)
		
		if result.Success {
			log.Printf("[+] Command %s completed successfully", cmd.TaskID)
		} else {
			log.Printf("[!] Command %s failed: %s", cmd.TaskID, result.Output)
		}
	}
}

func (b *Beacon) ExecuteCommand(cmd marshal.Command) marshal.TaskResult {
	result := marshal.TaskResult{
		TaskID:    cmd.TaskID,
		Timestamp: time.Now().Format(time.RFC3339),
		Success:   false,
	}
	
	switch cmd.Type {
	case "sleep":
		result.Output = fmt.Sprintf("Sleep command acknowledged: %s", cmd.Instruction)
		result.Success = true
		
	case "info":
		result.Output = fmt.Sprintf("System info request acknowledged: %s", cmd.Instruction)
		result.Success = true
		
	case "noop":
		result.Output = "No operation"
		result.Success = true
		
	default:
		result.Output = fmt.Sprintf("Unknown command type: %s", cmd.Type)
		result.Success = false
	}
	
	return result
}
