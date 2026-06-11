package jitter

import (
	"math/rand"
	"time"
)

// Engine implements adaptive jitter for polling intervals
type Engine struct {
	baseInterval time.Duration
	jitterPct    float64
	rng          *rand.Rand
}

// NewEngine creates a new jitter engine with the specified base interval and jitter percentage
// jitterPct should be between 0.0 and 1.0 (e.g., 0.3 for 30% jitter)
func NewEngine(baseInterval time.Duration, jitterPct float64) *Engine {
	return &Engine{
		baseInterval: baseInterval,
		jitterPct:    jitterPct,
		rng:          rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// NextInterval calculates the next polling interval with applied jitter
// The jitter is applied symmetrically (±jitterPct) around the base interval
func (e *Engine) NextInterval() time.Duration {
	if e.jitterPct <= 0 {
		return e.baseInterval
	}

	// Calculate jitter range: base ± (base * jitterPct)
	jitterRange := float64(e.baseInterval) * e.jitterPct
	
	// Generate random jitter between -jitterRange and +jitterRange
	jitter := (e.rng.Float64()*2 - 1) * jitterRange
	
	// Apply jitter to base interval
	nextInterval := time.Duration(float64(e.baseInterval) + jitter)
	
	// Ensure minimum interval of 1 second
	if nextInterval < time.Second {
		nextInterval = time.Second
	}
	
	return nextInterval
}

// Sleep pauses execution for a jittered interval
func (e *Engine) Sleep() {
	interval := e.NextInterval()
	time.Sleep(interval)
}

// SetBaseInterval updates the base polling interval
func (e *Engine) SetBaseInterval(interval time.Duration) {
	e.baseInterval = interval
}

// SetJitterPct updates the jitter percentage
func (e *Engine) SetJitterPct(pct float64) {
	e.jitterPct = pct
}
