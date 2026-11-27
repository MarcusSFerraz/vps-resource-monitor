package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Endpoint    string
	Token       string
	InstanceID  string
	Interval    time.Duration
	TriggerPort string
}

func Load() (*Config, error) {
	endpoint := os.Getenv("MONITOR_ENDPOINT")
	if endpoint == "" {
		return nil, fmt.Errorf("MONITOR_ENDPOINT is required")
	}

	token := os.Getenv("MONITOR_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("MONITOR_TOKEN is required")
	}

	instanceID := os.Getenv("MONITOR_INSTANCE_ID")
	if instanceID == "" {
		return nil, fmt.Errorf("MONITOR_INSTANCE_ID is required")
	}

	intervalStr := os.Getenv("MONITOR_INTERVAL")
	if intervalStr == "" {
		intervalStr = "30m"
	}
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		return nil, fmt.Errorf("invalid MONITOR_INTERVAL %q: %w", intervalStr, err)
	}
	if interval < time.Second {
		return nil, fmt.Errorf("MONITOR_INTERVAL must be at least 1s")
	}

	triggerPort := os.Getenv("MONITOR_TRIGGER_PORT")
	if triggerPort == "" {
		triggerPort = "9191"
	}

	return &Config{
		Endpoint:    endpoint,
		Token:       token,
		InstanceID:  instanceID,
		Interval:    interval,
		TriggerPort: triggerPort,
	}, nil
}
