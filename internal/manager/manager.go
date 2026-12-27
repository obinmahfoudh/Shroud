package manager

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"shroud/internal/client"
)

// Manager maintains desired state and active client to monitor changes
type Manager struct {
	mu             sync.Mutex
	enabled        bool
	desiredState   string // Possible States are: chat (online), away, dnd (makes it seem like you are in-game), mobile, offline
	activeClient   client.Client
	pollInterval   time.Duration
	onClientChange func(string)
}

// Creates new manager instance and returns pointer to it
func NewManager(pollInterval time.Duration) *Manager {
	return &Manager{
		enabled:      true,
		desiredState: "offline",
		pollInterval: pollInterval,
	}
}

// toggles presence enforcement on or off without quitting the app.
func (m *Manager) SetEnabled(enabled bool) {
	m.mu.Lock()
	m.enabled = enabled
	c := m.activeClient
	target := m.desiredState
	m.mu.Unlock()

	// If turning it back on and client is connected, apply the target status immediately
	if enabled && c != nil {
		if err := c.SetStatus(context.Background(), target); err != nil {
			log.Printf("[Manager] Failed to apply status on resume: %v", err)
		}
	}
}

// Start runs the polling loop until ctx is canceled.
func (m *Manager) Start(ctx context.Context) {
	ticker := time.NewTicker(m.pollInterval)
	defer ticker.Stop()

	m.tick(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.tick(ctx)
		}
	}
}

// Checks if a Client is running
func (m *Manager) DetectActiveClient() (client.Client, error) {
	// Check if LCU client is open
	lcu, err := client.DetectLCU()
	if err == nil {
		return lcu, nil
	}

	// No process was found
	return nil, fmt.Errorf("no active client found")
}

// Add a setter so main.go can register the callback
func (m *Manager) SetOnClientChange(fn func(string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onClientChange = fn
}

// Sets the intended state
func (m *Manager) SetTargetPresence(state string) {
	m.mu.Lock()
	m.desiredState = state
	c := m.activeClient
	enabled := m.enabled
	m.mu.Unlock()

	if !enabled {
		return
	}

	var err error
	if c == nil {
		c, err = m.DetectActiveClient()
		if err != nil {
			log.Printf("[Manager] Cannot set presence: %v", err)
			return
		}

		m.mu.Lock()
		m.activeClient = c
		m.mu.Unlock()
	}

	// Apply presence with valid client
	if err := c.SetStatus(context.Background(), state); err != nil {
		log.Printf("[Manager] Failed to set presence: %v", err)
	}
}

// Checks that state is the desired one and that the client is still open each tick.
func (m *Manager) tick(ctx context.Context) {
	m.mu.Lock()
	enabled := m.enabled
	target := m.desiredState
	c := m.activeClient
	m.mu.Unlock()

	// If there is no client then check if one is open
	if c == nil {
		detected, err := m.DetectActiveClient()
		if err != nil {
			return
		}
		log.Printf("[Manager] Connected to %s", detected.Name())
		m.mu.Lock()
		m.activeClient = detected
		cb := m.onClientChange
		m.mu.Unlock()
		c = detected
		if cb != nil {
			cb(detected.Name())
		}
	}

	if !enabled {
		return
	}

	// Get current status
	current, err := c.GetStatus(ctx)
	log.Printf("Get Status Poll: %s", current)
	// If we can't get it then we set the client to nil
	if err != nil {
		log.Printf("[Manager] Lost connection to %s: %v", c.Name(), err)
		m.mu.Lock()
		m.activeClient = nil
		cb := m.onClientChange
		m.mu.Unlock()

		if cb != nil {
			cb("None")
		}

		return
	}

	// Only re-apply if the client changed away from desiredState
	if current != target {
		if err := c.SetStatus(ctx, target); err != nil {
			log.Printf("[Manager] Failed to enforce presence: %v", err)
			return
		}
		log.Printf("[Manager] Enforced status: %s (was %s)", target, current)
	}
}
