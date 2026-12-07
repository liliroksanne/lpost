package services

import "lpost/internal/models"

type hostNetworkCounters struct{ received, sent uint64 }
type hostReading struct {
	idle, total       uint64
	ramUsed, ramTotal uint64
	network           map[uint64]hostNetworkCounters
}

type hostMeter struct {
	previous hostReading
	received uint64
	sent     uint64
}

func (m *hostMeter) snapshot() *models.StressLocalMetrics {
	next := readHostReading()
	prior := m.previous
	m.previous = next
	out := &models.StressLocalMetrics{RAMUsedBytes: next.ramUsed, RAMTotalBytes: next.ramTotal}
	if prior.total > 0 && next.total > prior.total && next.idle >= prior.idle {
		total, idle := next.total-prior.total, next.idle-prior.idle
		if idle <= total {
			cpu := 100 * float64(total-idle) / float64(total)
			out.CPUPercent = &cpu
		}
	}
	if next.network != nil {
		for id, after := range next.network {
			if before, ok := prior.network[id]; ok && after.received >= before.received && after.sent >= before.sent {
				m.received += after.received - before.received
				m.sent += after.sent - before.sent
			}
		}
		rx, tx := m.received, m.sent
		out.NetworkReceivedBytes, out.NetworkSentBytes = &rx, &tx
	}
	if out.CPUPercent == nil && out.RAMTotalBytes == 0 && out.NetworkReceivedBytes == nil {
		return nil
	}
	return out
}
