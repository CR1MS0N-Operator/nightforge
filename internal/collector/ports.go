package collector

import (
	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// PortServices maps known TCP ports to human-readable service names.
var PortServices = map[int]string{
	22:    "SSH",
	53:    "DNS",
	80:    "HTTP",
	443:   "HTTPS",
	5432:  "PostgreSQL",
	5672:  "RabbitMQ",
	6600:  "MPD",
	6444:  "K8s",
	7443:  "Mythic",
	7444:  "Ghostwriter",
	8065:  "Mattermost",
	8080:  "HTTP-alt",
	8585:  "MemLawb",
	8787:  "Headroom",
	8788:  "Headroom-local",
	8888:  "Hexstrike",
	9119:  "Hermes",
	9191:  "Dashboard",
	18234: "Bonsai",
	43439: "OpenCode",
	47657: "Hunk",
}

// GetPorts returns listening TCP ports from the shared listener scan.
// It falls back to an empty slice when the scan fails.
func GetPorts() []model.Port {
	return getListenerScan().ports
}
