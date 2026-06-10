package appmanager

import (
	"os"
	"strings"
	"sync/atomic"
)

var (
	workerNodes []string
	currIndex   uint64
)

func init() {
	nodesEnv := os.Getenv("WORKER_NODES")
	if nodesEnv != "" {
		workers := strings.Split(nodesEnv, ",")
		for _, w := range workers {
			w = strings.TrimSpace(w)
			if w != "" {
				// Remove trailing slash for consistency
				w = strings.TrimRight(w, "/")
				workerNodes = append(workerNodes, w)
			}
		}
	}
}

// GetNextWorkerURL returns the next worker URL using Round-Robin.
func GetNextWorkerURL() string {
	if len(workerNodes) == 0 {
		return "" // No workers configured, handle it locally
	}
	
	// Atomically increment the index
	idx := atomic.AddUint64(&currIndex, 1)
	return workerNodes[idx%uint64(len(workerNodes))]
}

// IsMasterNode checks if this current instance is the master node
func IsMasterNode() bool {
	return os.Getenv("MASTER_NODE") == "true"
}