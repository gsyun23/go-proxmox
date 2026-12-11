package pve

import (
	"context"

	"github.com/gsyun97/go-proxmox/internal/api"
)

// StorageService reads the storages of a node.
type StorageService struct{ api *api.Client }

// Storage is the status of a storage on a node. Sizes are 0 if the storage is not accessible.
//
// Upstream: pve-storage src/PVE/API2/Storage/Status.pm (index), src/PVE/Storage.pm (storage_info)
type Storage struct {
	// The storage identifier.
	Name string `json:"storage"`
	// Storage type.
	Type string `json:"type"`
	// Allowed storage content types, separated by commas.
	Content string `json:"content"`
	// Whether the storage is enabled.
	Enabled bool `json:"enabled"`
	// Whether the storage is accessible.
	Active bool `json:"active"`
	// Whether the storage is configured as shared between nodes.
	Shared bool `json:"shared"`
	// Total storage space in bytes.
	Total int64 `json:"total"`
	// Used storage space in bytes.
	Used int64 `json:"used"`
	// Available storage space in bytes.
	Avail int64 `json:"avail"`
	// Used fraction (used/total).
	UsedFraction float64 `json:"used_fraction"`
}

// Volume is a disk image, ISO image, backup or other file on a storage.
// Which fields are set depends on the storage type.
//
// Upstream: pve-storage src/PVE/API2/Storage/Content.pm (index), src/PVE/Storage.pm (volume_list),
// src/PVE/Storage/*Plugin.pm (list_images, list_volumes)
type Volume struct {
	// Volume identifier.
	ID string `json:"volid"`
	// Content type: images, rootdir, iso, vztmpl, backup, snippets or import. Not in the official API schema.
	Content string `json:"content"`
	// Volume type, for volumes of VMs and containers: vm-vol, vm-state or ct-vol.
	Type string `json:"vtype"`
	// Format identifier ('raw', 'qcow2', 'subvol', 'iso', 'tgz' ...).
	Format string `json:"format"`
	// Name of the volume. Only set by some storage types. Not in the official API schema.
	Name string `json:"name"`
	// VMID of the owner.
	VMID int `json:"vmid"`
	// Volume identifier of parent (for linked clones).
	Parent string `json:"parent"`
	// Volume size in bytes.
	Size int64 `json:"size"`
	// Approximate volume size in bytes. Present instead of 'size' for storages where determining the exact
	// size has technical limitations. Will typically be an upper bound on the actual size, but the exact
	// semantics depend on the storage plugin.
	ApproximateSize int64 `json:"approximate-size"`
	// Used space. Please note that most storage plugins do not report anything useful here.
	Used int64 `json:"used"`
	// Creation time (seconds since the UNIX Epoch).
	Created int64 `json:"ctime"`
	// Optional notes. If they contain multiple lines, only the first one is returned here.
	Notes string `json:"notes"`
	// Protection status. Currently only supported for backups.
	Protected bool `json:"protected"`
	// What was backed up, such as qemu or lxc. Not in the official API schema.
	Subtype string `json:"subtype"`
	// Set if the whole backup is encrypted: the fingerprint of the key, or '1'. Only useful for PBS storages.
	Encrypted string `json:"encrypted"`
	// Last backup verification result. Only useful for PBS storages.
	Verification *Verification `json:"verification"`
}

// Verification is the last verification result of a backup on a Proxmox Backup Server.
//
// Upstream: pve-storage src/PVE/API2/Storage/Content.pm (index)
type Verification struct {
	// Last backup verification state.
	State string `json:"state"`
	// Last backup verification UPID.
	UPID string `json:"upid"`
}

// ContentParams holds the parameters of StorageService.Content.
type ContentParams struct {
	// Only list content of this type.
	Content string `json:"content,omitzero"`
	// Only list images for this VM.
	VMID int `json:"vmid,omitzero"`
}

// List lists the storages of a node with their status.
//
//	GET /nodes/{node}/storage
//
// Permissions: Only list entries where you have 'Datastore.Audit' or 'Datastore.AllocateSpace' permissions on
// '/storage/<storage>'.
//
// Upstream: pve-storage src/PVE/API2/Storage/Status.pm (index)
func (s *StorageService) List(ctx context.Context, node string) ([]Storage, error) {
	return api.Call[[]Storage](ctx, s.api, "GET /nodes/{node}/storage", nil, node)
}

// Content lists the content of a storage.
//
//	GET /nodes/{node}/storage/{storage}/content
//
// Permissions: Any of Datastore.Audit, Datastore.AllocateSpace on /storage/{storage}
//
// Upstream: pve-storage src/PVE/API2/Storage/Content.pm (index)
func (s *StorageService) Content(ctx context.Context, node, storage string, params ContentParams) ([]Volume, error) {
	return api.Call[[]Volume](ctx, s.api, "GET /nodes/{node}/storage/{storage}/content", params, node, storage)
}
