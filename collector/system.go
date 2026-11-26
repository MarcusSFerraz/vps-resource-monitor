package collector

import (
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type SystemMetrics struct {
	Hostname      string        `json:"hostname"`
	UptimeSeconds uint64        `json:"tempo_ativo_segundos"`
	CPU           CPUMetrics    `json:"cpu"`
	Memory        MemoryMetrics `json:"memoria"`
	Disk          []DiskMetrics `json:"disco"`
	Network       NetMetrics    `json:"rede"`
}

type CPUMetrics struct {
	Cores        int     `json:"nucleos"`
	UsagePercent float64 `json:"uso_percentual"`
}

type MemoryMetrics struct {
	TotalMB      float64 `json:"total_mb"`
	UsedMB       float64 `json:"usado_mb"`
	AvailableMB  float64 `json:"disponivel_mb"`
	UsagePercent float64 `json:"uso_percentual"`
}

type DiskMetrics struct {
	Path         string  `json:"caminho"`
	TotalGB      float64 `json:"total_gb"`
	UsedGB       float64 `json:"usado_gb"`
	FreeGB       float64 `json:"livre_gb"`
	UsagePercent float64 `json:"uso_percentual"`
}

type NetMetrics struct {
	BytesSent uint64 `json:"bytes_enviados"`
	BytesRecv uint64 `json:"bytes_recebidos"`
}

func CollectSystem() (*SystemMetrics, error) {
	hostInfo, err := host.Info()
	if err != nil {
		return nil, err
	}

	cores, err := cpu.Counts(true)
	if err != nil {
		return nil, err
	}
	percents, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}
	cpuUsage := 0.0
	if len(percents) > 0 {
		cpuUsage = percents[0]
	}

	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}
	var disks []DiskMetrics
	for _, p := range partitions {
		usage, err := disk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}
		disks = append(disks, DiskMetrics{
			Path:         p.Mountpoint,
			TotalGB:      round2(float64(usage.Total) / 1024 / 1024 / 1024),
			UsedGB:       round2(float64(usage.Used) / 1024 / 1024 / 1024),
			FreeGB:       round2(float64(usage.Free) / 1024 / 1024 / 1024),
			UsagePercent: round2(usage.UsedPercent),
		})
	}

	netStats, err := net.IOCounters(false)
	if err != nil {
		return nil, err
	}
	var bytesSent, bytesRecv uint64
	if len(netStats) > 0 {
		bytesSent = netStats[0].BytesSent
		bytesRecv = netStats[0].BytesRecv
	}

	return &SystemMetrics{
		Hostname:      hostInfo.Hostname,
		UptimeSeconds: hostInfo.Uptime,
		CPU: CPUMetrics{
			Cores:        cores,
			UsagePercent: round2(cpuUsage),
		},
		Memory: MemoryMetrics{
			TotalMB:      round2(float64(vmStat.Total) / 1024 / 1024),
			UsedMB:       round2(float64(vmStat.Used) / 1024 / 1024),
			AvailableMB:  round2(float64(vmStat.Available) / 1024 / 1024),
			UsagePercent: round2(vmStat.UsedPercent),
		},
		Disk:    disks,
		Network: NetMetrics{BytesSent: bytesSent, BytesRecv: bytesRecv},
	}, nil
}

func round2(f float64) float64 {
	return float64(int(f*100+0.5)) / 100
}
