package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

const logInterval = 10 * time.Second

func main() {
	for {
		systemLog()
	}
}

func systemLog() {
	// parameters to log
	ram, _ := mem.VirtualMemory()
	cpus, _ := cpu.Percent(logInterval, false)
	partitions, _ := disk.Partitions(false)

	// log
	fmt.Printf("RAM Total: %v, Free:%v, UsedPercent:%v\n", byteToGigabyte(ram.Total), byteToGigabyte(ram.Free), percentTo2Decimal(ram.UsedPercent))

	for i, cpu := range cpus {
		fmt.Printf("CPU %v Usage: %v\n", i+1, percentTo2Decimal(cpu))
	}

	for i, partition := range partitions {
		usage, _ := disk.Usage(partition.Mountpoint)
		fmt.Printf("Disk %v Total: %v, Free:%v, UsedPercent:%v\n", i+1, byteToGigabyte(usage.Total), byteToGigabyte(usage.Free), percentTo2Decimal(usage.UsedPercent))
	}
}
