package raft

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Represents the state of a node in the Raft consensus algorithm
type State int

const (
	Follower State = iota
	Candidate
	Leader
)

// LogEntry represents a command to be replicated across the cluster
type LogEntry struct {
	Term    int
	Command string
}

// RaftNode represents a single server in the distributed cluster
type RaftNode struct {
	mu sync.Mutex

	ID    int
	Peers []int
	State State

	// Persistent state on all servers
	CurrentTerm int
	VotedFor    int
	Log         []LogEntry

	// Volatile state on all servers
	CommitIndex int
	LastApplied int

	// Volatile state on leaders
	NextIndex  map[int]int
	MatchIndex map[int]int

	// Simulation channels
	electionTimer *time.Timer
}

func NewRaftNode(id int, peers []int) *RaftNode {
	rn := &RaftNode{
		ID:          id,
		Peers:       peers,
		State:       Follower,
		CurrentTerm: 0,
		VotedFor:    -1,
		Log:         make([]LogEntry, 0),
		NextIndex:   make(map[int]int),
		MatchIndex:  make(map[int]int),
	}
	return rn
}

func (rn *RaftNode) Start() {
	rn.resetElectionTimer()
	go rn.loop()
}

func (rn *RaftNode) loop() {
	for {
		select {
		case <-rn.electionTimer.C:
			rn.startElection()
		}
	}
}

func (rn *RaftNode) resetElectionTimer() {
	if rn.electionTimer != nil {
		rn.electionTimer.Stop()
	}
	// Randomized election timeout (150ms to 300ms)
	timeout := time.Duration(150+rand.Intn(150)) * time.Millisecond
	rn.electionTimer = time.NewTimer(timeout)
}

func (rn *RaftNode) startElection() {
	rn.mu.Lock()
	rn.State = Candidate
	rn.CurrentTerm++
	rn.VotedFor = rn.ID
	currentTerm := rn.CurrentTerm
	rn.mu.Unlock()

	fmt.Printf("[Raft-Node %d] Election timeout! Starting election for Term %d...\n", rn.ID, currentTerm)

	// Simulate gathering votes (In a real system, send RequestVote RPCs)
	votes := 1 // Vote for self

	// Simulate receiving votes from majority
	if len(rn.Peers) > 0 {
		votes += len(rn.Peers) / 2
	}

	if votes > len(rn.Peers)/2 {
		rn.mu.Lock()
		if rn.State == Candidate && rn.CurrentTerm == currentTerm {
			fmt.Printf("[Raft-Node %d] Won election! Transitioning to LEADER for Term %d.\n", rn.ID, currentTerm)
			rn.State = Leader
			// Simulate sending heartbeats
			go rn.sendHeartbeats()
		}
		rn.mu.Unlock()
	}

	rn.resetElectionTimer()
}

func (rn *RaftNode) sendHeartbeats() {
	for {
		rn.mu.Lock()
		if rn.State != Leader {
			rn.mu.Unlock()
			return
		}
		term := rn.CurrentTerm
		rn.mu.Unlock()

		fmt.Printf("[Raft-Node %d] Sending AppendEntries (Heartbeat) for Term %d\n", rn.ID, term)
		time.Sleep(50 * time.Millisecond) // Heartbeat interval
	}
}

// Propose a command to the cluster (only accepted by Leader)
func (rn *RaftNode) Propose(command string) bool {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	if rn.State != Leader {
		return false
	}

	fmt.Printf("[Raft-Node %d] Leader accepting new command: '%s'\n", rn.ID, command)
	rn.Log = append(rn.Log, LogEntry{Term: rn.CurrentTerm, Command: command})
	// In reality, wait for majority append before committing
	return true
}
