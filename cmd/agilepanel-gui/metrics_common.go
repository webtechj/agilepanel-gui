package main

import "fmt"

type MemInfo struct {
	Total float64 `json:"total"`
	Used  float64 `json:"used"`
	Pct   float64 `json:"pct"`
}

type BandwidthInfo struct {
	TotalRxGB    float64 `json:"total_rx_gb"`
	TotalTxGB    float64 `json:"total_tx_gb"`
	TotalGB      float64 `json:"total_gb"`
	RxSpeedBps   float64 `json:"rx_speed_bps"`
	TxSpeedBps   float64 `json:"tx_speed_bps"`
	RxSpeedStr   string  `json:"rx_speed_str"`
	TxSpeedStr   string  `json:"tx_speed_str"`
	TotalRateStr string  `json:"total_rate_str"`
	Interface    string  `json:"interface"`
}

func formatByteRate(bytesPerSec float64) string {
	if bytesPerSec >= 1024*1024*1024 {
		return fmt.Sprintf("%.2f GB/s", bytesPerSec/(1024*1024*1024))
	} else if bytesPerSec >= 1024*1024 {
		return fmt.Sprintf("%.2f MB/s", bytesPerSec/(1024*1024))
	} else if bytesPerSec >= 1024 {
		return fmt.Sprintf("%.1f KB/s", bytesPerSec/1024)
	}
	return fmt.Sprintf("%.0f B/s", bytesPerSec)
}
