package pve

import (
	"context"

	"github.com/gsyun97/go-proxmox/internal/api"
)

// NodeService reads the nodes of the cluster.
type NodeService struct{ api *api.Client }

// Node is a node in the list of the cluster. Usage values are 0 if the node is offline or if you do not have
// the Sys.Audit permission on it.
//
// Upstream: pve-manager PVE/API2/Nodes.pm (index of PVE::API2::Nodes), PVE/API2Tools.pm (extract_node_stats)
type Node struct {
	// Resource ID in the form node/NAME. Not in the official API schema.
	ID string `json:"id"`
	// The cluster node name.
	Name string `json:"node"`
	// Always node. Not in the official API schema.
	Type string `json:"type"`
	// Node status: unknown, online or offline.
	Status string `json:"status"`
	// Support level.
	Level string `json:"level"`
	// The SSL fingerprint for the node certificate.
	SSLFingerprint string `json:"ssl_fingerprint"`
	// Node uptime in seconds.
	Uptime int64 `json:"uptime"`
	// CPU utilization, as a fraction (0 to 1).
	CPU float64 `json:"cpu"`
	// Number of available CPUs.
	MaxCPU int `json:"maxcpu"`
	// Used memory in bytes.
	Mem int64 `json:"mem"`
	// Total memory in bytes.
	MaxMem int64 `json:"maxmem"`
	// Used space of the root file system in bytes. Not in the official API schema.
	Disk int64 `json:"disk"`
	// Size of the root file system in bytes. Not in the official API schema.
	MaxDisk int64 `json:"maxdisk"`
}

// NodeStatus is the status of a node.
//
// Upstream: pve-manager PVE/API2/Nodes.pm (status)
type NodeStatus struct {
	// The uptime of the system (including time spent in suspend), in seconds.
	Uptime int64 `json:"uptime"`
	// Sum of how much time each core has spent idle, in seconds.
	Idle int64 `json:"idle"`
	// The PVE version string.
	PVEVersion string `json:"pveversion"`
	// Kernel name, release and version in one string. Not in the official API schema.
	KernelVersion string `json:"kversion"`
	// Meta-information about the currently booted kernel of this node.
	Kernel Kernel `json:"current-kernel"`
	// Meta-information about the boot mode.
	Boot Boot `json:"boot-info"`
	// Current CPU usage, as a fraction (0 to 1).
	CPU float64 `json:"cpu"`
	// Fraction of time spent waiting for IO (0 to 1). Not in the official API schema.
	Wait float64 `json:"wait"`
	// Information about the CPU.
	CPUInfo CPUInfo `json:"cpuinfo"`
	// An array of load avg for 1, 5 and 15 minutes respectively. PVE sends the numbers as strings.
	LoadAvg []float64 `json:"loadavg"`
	// Memory usage.
	Memory NodeMemory `json:"memory"`
	// Swap usage. Not in the official API schema.
	Swap NodeSwap `json:"swap"`
	// State of kernel same-page merging (KSM). Not in the official API schema.
	KSM NodeKSM `json:"ksm"`
	// Usage of the root filesystem.
	RootFS NodeRootFS `json:"rootfs"`
}

// Kernel is the currently booted kernel of a node.
//
// Upstream: pve-manager PVE/API2/Nodes.pm (get_current_kernel_info)
type Kernel struct {
	// OS kernel name (e.g., "Linux").
	Name string `json:"sysname"`
	// OS kernel release (e.g., "6.8.0").
	Release string `json:"release"`
	// OS kernel version with build info.
	Version string `json:"version"`
	// Hardware (architecture) type.
	Machine string `json:"machine"`
}

// Boot is the boot mode of a node.
//
// Upstream: pve-manager PVE/API2/Nodes.pm (get_boot_mode_info)
type Boot struct {
	// Through which firmware the system got booted: efi or legacy-bios.
	Mode string `json:"mode"`
	// Whether the system is booted in secure mode. Only applicable for the "efi" mode.
	SecureBoot bool `json:"secureboot"`
}

// CPUInfo is the CPU of a node.
//
// Upstream: pve-common src/PVE/ProcFSTools.pm (read_cpuinfo)
type CPUInfo struct {
	// The CPU model.
	Model string `json:"model"`
	// The CPU vendor. Not in the official API schema.
	Vendor string `json:"vendor"`
	// The CPU family. Not in the official API schema.
	Family string `json:"family"`
	// The CPU flags, separated by spaces. Not in the official API schema.
	Flags string `json:"flags"`
	// Clock speed in MHz. PVE sends the number as a string. Not in the official API schema.
	MHz float64 `json:"mhz"`
	// The number of CPU sockets.
	Sockets int `json:"sockets"`
	// The number of physical cores of the CPU.
	Cores int `json:"cores"`
	// The number of logical threads of the CPU.
	CPUs int `json:"cpus"`
	// Whether the CPU supports hardware virtualization. Not in the official API schema.
	HVM bool `json:"hvm"`
	// Clock ticks per second of the kernel. Not in the official API schema.
	UserHz int `json:"user_hz"`
}

// NodeMemory is the memory usage of a node.
//
// Upstream: pve-common src/PVE/ProcFSTools.pm (read_meminfo)
type NodeMemory struct {
	// The total memory in bytes.
	Total int64 `json:"total"`
	// The used memory in bytes.
	Used int64 `json:"used"`
	// The free memory in bytes.
	Free int64 `json:"free"`
	// The available memory in bytes.
	Available int64 `json:"available"`
}

// NodeSwap is the swap usage of a node.
//
// Upstream: pve-common src/PVE/ProcFSTools.pm (read_meminfo)
type NodeSwap struct {
	// The total swap in bytes. Not in the official API schema.
	Total int64 `json:"total"`
	// The used swap in bytes. Not in the official API schema.
	Used int64 `json:"used"`
	// The free swap in bytes. Not in the official API schema.
	Free int64 `json:"free"`
}

// NodeKSM is the state of kernel same-page merging (KSM) of a node.
//
// Upstream: pve-common src/PVE/ProcFSTools.pm (read_meminfo)
type NodeKSM struct {
	// Shared memory in bytes. Not in the official API schema.
	Shared int64 `json:"shared"`
}

// NodeRootFS is the usage of the root filesystem of a node.
//
// Upstream: pve-manager PVE/API2/Nodes.pm (status)
type NodeRootFS struct {
	// The total size of the root filesystem in bytes.
	Total int64 `json:"total"`
	// The used bytes in the root filesystem.
	Used int64 `json:"used"`
	// The free bytes on the root filesystem.
	Free int64 `json:"free"`
	// The available bytes in the root filesystem.
	Avail int64 `json:"avail"`
}

// List lists the nodes of the cluster.
//
//	GET /nodes
//
// Permissions: Accessible by all authenticated users.
//
// Upstream: pve-manager PVE/API2/Nodes.pm (index of PVE::API2::Nodes)
func (s *NodeService) List(ctx context.Context) ([]Node, error) {
	return api.Call[[]Node](ctx, s.api, "GET /nodes", nil)
}

// Status gets the status of a node.
//
//	GET /nodes/{node}/status
//
// Permissions: Sys.Audit on /nodes/{node}
//
// Upstream: pve-manager PVE/API2/Nodes.pm (status)
func (s *NodeService) Status(ctx context.Context, node string) (NodeStatus, error) {
	return api.Call[NodeStatus](ctx, s.api, "GET /nodes/{node}/status", nil, node)
}
