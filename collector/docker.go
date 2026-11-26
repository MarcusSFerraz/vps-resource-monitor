package collector

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

type ContainerMetrics struct {
	ID            string  `json:"id"`
	Name          string  `json:"nome"`
	Image         string  `json:"imagem"`
	Status        string  `json:"status"`
	CPUPercent    float64 `json:"cpu_percentual"`
	MemoryUsedMB  float64 `json:"memoria_usado_mb"`
	MemoryLimitMB float64 `json:"memoria_limite_mb"`
	MemoryPercent float64 `json:"memoria_percentual"`
	UptimeSeconds int64   `json:"tempo_ativo_segundos"`
}

func CollectContainers() ([]ContainerMetrics, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	ctx := context.Background()
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, err
	}

	metrics := make([]ContainerMetrics, 0, len(containers))
	for _, c := range containers {
		m := ContainerMetrics{
			ID:     c.ID[:12],
			Image:  c.Image,
			Status: c.State,
		}
		if len(c.Names) > 0 {
			m.Name = c.Names[0][1:] // remove leading /
		}

		if c.State == "running" {
			m.UptimeSeconds = uptimeFromCreated(ctx, cli, c.ID)
			fillStats(ctx, cli, c.ID, &m)
		}

		metrics = append(metrics, m)
	}

	return metrics, nil
}

func uptimeFromCreated(ctx context.Context, cli *client.Client, id string) int64 {
	inspect, err := cli.ContainerInspect(ctx, id)
	if err != nil || inspect.State == nil {
		return 0
	}
	started, err := time.Parse(time.RFC3339Nano, inspect.State.StartedAt)
	if err != nil {
		return 0
	}
	return int64(time.Since(started).Seconds())
}

func fillStats(ctx context.Context, cli *client.Client, id string, m *ContainerMetrics) {
	resp, err := cli.ContainerStats(ctx, id, false)
	if err != nil {
		log.Printf("container %s stats error: %v", id[:12], err)
		return
	}
	defer func() {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()

	var stats types.StatsJSON
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return
	}

	m.CPUPercent = round2(calcCPUPercent(&stats))

	memUsed := float64(stats.MemoryStats.Usage) - float64(memCache(&stats.MemoryStats))
	memLimit := float64(stats.MemoryStats.Limit)

	m.MemoryUsedMB = round2(memUsed / 1024 / 1024)

	// Docker reports "unlimited" as a very large value (~2^62); skip the limit in that case
	const unlimitedThreshold = float64(1 << 62)
	if memLimit > 0 && memLimit < unlimitedThreshold {
		m.MemoryLimitMB = round2(memLimit / 1024 / 1024)
		if memLimit > 0 {
			m.MemoryPercent = round2((memUsed / memLimit) * 100)
		}
	}
}

// memCache returns the page cache bytes to subtract from Usage.
// Handles both cgroup v1 (cache key) and cgroup v2 (inactive_file key).
func memCache(ms *types.MemoryStats) uint64 {
	if v, ok := ms.Stats["total_inactive_file"]; ok {
		return v
	}
	if v, ok := ms.Stats["inactive_file"]; ok {
		return v
	}
	if v, ok := ms.Stats["cache"]; ok {
		return v
	}
	return 0
}

func calcCPUPercent(stats *types.StatsJSON) float64 {
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage) - float64(stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage) - float64(stats.PreCPUStats.SystemUsage)
	numCPUs := float64(stats.CPUStats.OnlineCPUs)
	if numCPUs == 0 {
		numCPUs = float64(len(stats.CPUStats.CPUUsage.PercpuUsage))
	}
	if systemDelta > 0 && cpuDelta > 0 && numCPUs > 0 {
		return (cpuDelta / systemDelta) * numCPUs * 100.0
	}
	return 0.0
}
