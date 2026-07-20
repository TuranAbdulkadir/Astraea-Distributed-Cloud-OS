# Astraea-Distributed-Cloud-OS ☁️⚓

![Architecture](https://img.shields.io/badge/Architecture-Cloud%20Orchestration-blue)
![Language](https://img.shields.io/badge/Core-Go%20/%20C-orange)
![License](https://img.shields.io/badge/License-MIT-green)

A completely custom **Distributed Cloud Orchestration Engine** and **Container Runtime**, built from scratch in Go and C.

Astraea is an enterprise-grade system designed to emulate the core architectures of Kubernetes and Docker. It manages clusters of nodes, schedules workloads using advanced heuristics, ensures high availability via Raft consensus, and isolates processes at the Linux Kernel level using Namespaces and Cgroups.

## 🚀 System Architecture

```mermaid
graph TD
    subgraph Master Node
        API[HTTP API Server]
        Raft[Raft Consensus Engine - Leader]
        Sched[AI/Heuristic Scheduler]
    end
    
    subgraph Worker Node 1
        CGo1[CGo Runtime Bridge]
        CR1[C Container Runtime]
        PID1[Isolated PID Namespace]
    end
    
    subgraph Worker Node 2
        CGo2[CGo Runtime Bridge]
        CR2[C Container Runtime]
        PID2[Isolated PID Namespace]
    end
    
    API --> Sched
    Sched -->|Assigns Pod| Worker Node 1
    
    Worker Node 1 --> CGo1
    CGo1 --> CR1
    CR1 -->|clone syscall| PID1
    
    Raft -.->|Heartbeats| RaftFollower1[Worker 1 Consensus]
    Raft -.->|Heartbeats| RaftFollower2[Worker 2 Consensus]
```

### Core Components
1. **Raft Consensus Engine (`pkg/raft/`):** A custom implementation of the Raft distributed consensus algorithm. Ensures that even if the Master node crashes, a new leader is elected seamlessly, preventing split-brain scenarios.
2. **Cluster Scheduler (`pkg/scheduler/`):** Analyzes incoming Pod requests and available Worker Node resources (CPU/RAM). Uses scoring algorithms to tightly pack workloads or distribute them for high availability.
3. **Container Runtime (`runtime_c/` & `pkg/runtime/`):** Bypasses Docker entirely. Uses Go's `CGo` to interface directly with a custom C engine that executes the Linux `clone()` system call with `CLONE_NEWPID`, `CLONE_NEWUTS`, and `CLONE_NEWNS` flags to create completely isolated processes on the host machine.

## 🛠️ Build & Run

```bash
# Build the Go API, Scheduler, and CGo Container Runtime
go build -o astraea ./cmd/astraea/main.go
./astraea
```
*(Note: True container isolation requires running on Linux with root privileges).*

## 👨‍💻 Author
**Abdulkadir Turan** - Distributed Systems & Cloud Engineer

## 📜 License
MIT License.
