package scheduler

import (
	"fmt"
	"math/rand"
	"sort"
)

type Node struct {
	ID          string
	CpuTotal    int
	CpuUsed     int
	MemoryTotal int
	MemoryUsed  int
}

type Pod struct {
	ID        string
	CpuReq    int
	MemoryReq int
}

type Scheduler struct {
	Nodes []*Node
}

func NewScheduler(nodes []*Node) *Scheduler {
	return &Scheduler{Nodes: nodes}
}

// Schedule determines the best Node for a given Pod using a scoring algorithm
func (s *Scheduler) Schedule(pod *Pod) (*Node, error) {
	fmt.Printf("[Scheduler] Attempting to schedule Pod %s (CPU: %d, Mem: %d)\n", pod.ID, pod.CpuReq, pod.MemoryReq)

	// 1. Filter phase (Predicate)
	var feasibleNodes []*Node
	for _, node := range s.Nodes {
		if node.CpuTotal-node.CpuUsed >= pod.CpuReq && node.MemoryTotal-node.MemoryUsed >= pod.MemoryReq {
			feasibleNodes = append(feasibleNodes, node)
		}
	}

	if len(feasibleNodes) == 0 {
		return nil, fmt.Errorf("no feasible nodes found for Pod %s", pod.ID)
	}

	// 2. Score phase (Priority)
	// We want to pack nodes tightly or spread them out. Let's do a simple Least-Requested heuristic.
	type NodeScore struct {
		node  *Node
		score int
	}
	
	var scores []NodeScore
	for _, node := range feasibleNodes {
		// Higher score = more available resources = better
		score := (node.CpuTotal - node.CpuUsed) + (node.MemoryTotal - node.MemoryUsed)
		scores = append(scores, NodeScore{node: node, score: score})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score // Descending
	})

	bestNode := scores[0].node
	fmt.Printf("[Scheduler] Selected Node %s (Score: %d) for Pod %s\n", bestNode.ID, scores[0].score, pod.ID)
	
	// Temporarily allocate resources
	bestNode.CpuUsed += pod.CpuReq
	bestNode.MemoryUsed += pod.MemoryReq

	return bestNode, nil
}
