package main

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/mem"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetMemoryUsage returns the current memory usage as a percentage
func (a *App) GetMemoryUsage() float64 {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return 0.0
	}
	return vmStat.UsedPercent
}

// GetMemoryDetails returns detailed memory information
func (a *App) GetMemoryDetails() map[string]interface{} {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"total":   float64(vmStat.Total) / (1024 * 1024 * 1024), // GB
		"used":    float64(vmStat.Used) / (1024 * 1024 * 1024),  // GB
		"free":    float64(vmStat.Free) / (1024 * 1024 * 1024),  // GB
		"percent": vmStat.UsedPercent,
	}
}

// GetCPUUsage returns CPU usage as a percentage
func (a *App) GetCPUUsage() float64 {
	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil || len(cpuPercent) == 0 {
		return 0.0
	}
	return cpuPercent[0]
}

// GetCPUDetails returns CPU usage per core
func (a *App) GetCPUDetails() []float64 {
	cpuPercent, err := cpu.Percent(time.Second, true)
	if err != nil {
		return []float64{}
	}
	return cpuPercent
}
