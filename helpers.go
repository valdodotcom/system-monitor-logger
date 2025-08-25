package main

import (
    "fmt"
    "math"
)

func byteToGigabyte(byteVal uint64) string {
    gb := float64(byteVal) / (1024.0 * 1024.0 * 1024.0)
    return fmt.Sprintf("%.2f GB", gb)
}

func percentTo2Decimal(percent float64) float64 {
    return math.Round(percent*100) / 100 // round to 2 decimal places
}