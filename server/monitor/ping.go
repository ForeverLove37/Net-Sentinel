package monitor

import (
	"fmt"
	"net"
	"net-sentinel/model"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

func PingICMP(host string) (latency float64, packetLoss float64, status bool) {
	pinger, err := probing.NewPinger(host)
	if err != nil {
		return 0, 100, false
	}

	pinger.Count = 4
	pinger.Timeout = 5 * time.Second
	pinger.SetPrivileged(true)

	err = pinger.Run()
	if err != nil {
		return 0, 100, false
	}

	stats := pinger.Statistics()
	if stats.PacketsRecv == 0 {
		return 0, 100, false
	}

	return float64(stats.AvgRtt.Milliseconds()), stats.PacketLoss, true
}

func PingTCP(host string, port int) (latency float64, packetLoss float64, status bool) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), 5*time.Second)
	if err != nil {
		return 0, 100, false
	}
	defer conn.Close()

	elapsed := time.Since(start)
	return float64(elapsed.Milliseconds()), 0, true
}

func CheckNode(node *model.Node) []model.PingResult {
	results := []model.PingResult{}

	// ICMP check
	latency, packetLoss, status := PingICMP(node.Host)
	results = append(results, model.PingResult{
		NodeID:     node.ID,
		CheckType:  "icmp",
		Latency:    latency,
		PacketLoss: packetLoss,
		Status:     status,
		CreatedAt:  time.Now(),
	})

	// TCP check if port is specified
	if node.Port > 0 {
		latency, packetLoss, status := PingTCP(node.Host, node.Port)
		results = append(results, model.PingResult{
			NodeID:     node.ID,
			CheckType:  "tcp",
			Latency:    latency,
			PacketLoss: packetLoss,
			Status:     status,
			CreatedAt:  time.Now(),
		})
	}

	return results
}
