package main

import (
	"log"
	"sync"
	"time"

	"exportar-uso-recurso/collector"
	"exportar-uso-recurso/config"
	"exportar-uso-recurso/sender"
	"exportar-uso-recurso/trigger"
)

type Payload struct {
	InstanceID  string                       `json:"id_instancia"`
	CollectedAt string                       `json:"coletado_em"`
	System      *collector.SystemMetrics     `json:"sistema"`
	Containers  []collector.ContainerMetrics `json:"containers"`
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log.Printf("starting monitor | instance=%s interval=%s trigger_port=%s",
		cfg.InstanceID, cfg.Interval, cfg.TriggerPort)

	s := sender.New(cfg.Endpoint, cfg.Token)

	var mu sync.Mutex // prevents concurrent collections
	collect := func() {
		if !mu.TryLock() {
			log.Println("collection already in progress, skipping")
			return
		}
		defer mu.Unlock()

		log.Println("collecting metrics...")

		sys, err := collector.CollectSystem()
		if err != nil {
			log.Printf("system collector error: %v", err)
			return
		}

		containers, err := collector.CollectContainers()
		if err != nil {
			log.Printf("docker collector error: %v", err)
			containers = []collector.ContainerMetrics{}
		}

		payload := Payload{
			InstanceID:  cfg.InstanceID,
			CollectedAt: time.Now().UTC().Format(time.RFC3339),
			System:      sys,
			Containers:  containers,
		}

		if err := s.Send(payload); err != nil {
			log.Printf("send error: %v", err)
			return
		}

		log.Printf("sent | containers=%d cpu=%.1f%% mem=%.1f%%",
			len(containers),
			sys.CPU.UsagePercent,
			sys.Memory.UsagePercent,
		)
	}

	// collect immediately on startup
	collect()

	// trigger server for force-collect
	srv := trigger.New(cfg.TriggerPort, cfg.Token, collect)
	go srv.Start()

	// scheduled collection
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for range ticker.C {
		collect()
	}
}
