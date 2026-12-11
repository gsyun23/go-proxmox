package pbs

import (
	"context"

	"github.com/gsyun97/go-proxmox/internal/api"
)

// DatastoreService reads datastores and the backups in them.
type DatastoreService struct{ api *api.Client }

// Datastore is basic information about a datastore.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (DataStoreListItem)
type Datastore struct {
	// Datastore name.
	Name string `json:"store"`
	// Comment.
	Comment string `json:"comment"`
	// Current mounting status of a datastore, useful for removable datastores: mounted, notmounted or
	// nonremovable.
	MountStatus string `json:"mount-status"`
	// If the datastore is in maintenance mode, information about it.
	Maintenance string `json:"maintenance"`
	// Datastore backend type: filesystem or s3.
	BackendType string `json:"backend-type"`
}

// DatastoreStatus is the status of a datastore.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (DataStoreStatus)
type DatastoreStatus struct {
	// Total space (bytes).
	Total int64 `json:"total"`
	// Used space (bytes).
	Used int64 `json:"used"`
	// Available space (bytes).
	Avail int64 `json:"avail"`
	// Status of last GC.
	GCStatus *GCStatus `json:"gc-status"`
	// Number of groups and snapshots.
	Counts *Counts `json:"counts"`
	// Datastore backend type: filesystem or s3.
	BackendType string `json:"backend-type"`
	// S3 backend statistics (on datastores with s3 backend only).
	S3Statistics *S3Statistics `json:"s3-statistics"`
}

// Counts holds the number of groups and snapshots per backup type.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (Counts)
type Counts struct {
	// The counts for CT backups.
	CT TypeCounts `json:"ct"`
	// The counts for Host backups.
	Host TypeCounts `json:"host"`
	// The counts for VM backups.
	VM TypeCounts `json:"vm"`
	// The counts for other backup types.
	Other TypeCounts `json:"other"`
}

// TypeCounts holds the number of groups and snapshots of one backup type.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (TypeCounts)
type TypeCounts struct {
	// The number of groups of the type.
	Groups int64 `json:"groups"`
	// The number of snapshots of the type.
	Snapshots int64 `json:"snapshots"`
}

// GCStatus is the status of a garbage collection (GC).
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (GarbageCollectionStatus)
type GCStatus struct {
	// UPID (unique task ID) of the garbage collection task.
	UPID string `json:"upid"`
	// Number of processed index files.
	IndexFileCount int64 `json:"index-file-count"`
	// Sum of bytes referenced by index files.
	IndexDataBytes int64 `json:"index-data-bytes"`
	// Bytes used on disk.
	DiskBytes int64 `json:"disk-bytes"`
	// Chunks used on disk.
	DiskChunks int64 `json:"disk-chunks"`
	// Sum of removed bytes.
	RemovedBytes int64 `json:"removed-bytes"`
	// Number of removed chunks.
	RemovedChunks int64 `json:"removed-chunks"`
	// Sum of pending bytes (pending removal - kept for safety).
	PendingBytes int64 `json:"pending-bytes"`
	// Number of pending chunks (pending removal - kept for safety).
	PendingChunks int64 `json:"pending-chunks"`
	// Number of chunks marked as .bad by verify that have been removed by GC.
	RemovedBad int64 `json:"removed-bad"`
	// Number of chunks still marked as .bad after garbage collection.
	StillBad int64 `json:"still-bad"`
	// Statistics of atime update cache.
	CacheStats *GCCacheStats `json:"cache-stats"`
}

// GCCacheStats holds statistics of the atime update cache of the garbage collection.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (GarbageCollectionCacheStats)
type GCCacheStats struct {
	// Number of atime update cache hits.
	Hits int64 `json:"hits"`
	// Number of atime update cache misses.
	Misses int64 `json:"misses"`
}

// S3Statistics holds statistics specific to the S3 backend.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (S3Statistics)
type S3Statistics struct {
	// Total downloaded (bytes).
	Downloaded int64 `json:"downloaded"`
	// Total uploaded (bytes).
	Uploaded int64 `json:"uploaded"`
	// Get requests.
	Get int64 `json:"get"`
	// Post requests.
	Post int64 `json:"post"`
	// Put requests.
	Put int64 `json:"put"`
	// Head requests.
	Head int64 `json:"head"`
	// Delete requests.
	Delete int64 `json:"delete"`
}

// Snapshot is basic information about a backup snapshot.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (SnapshotListItem)
type Snapshot struct {
	// Backup type: vm, ct or host.
	Type string `json:"backup-type"`
	// Backup ID. The VMID for backups of VMs and containers.
	ID string `json:"backup-id"`
	// Backup time, in seconds since the UNIX epoch.
	Time int64 `json:"backup-time"`
	// The first line from manifest "notes".
	Comment string `json:"comment"`
	// The result of the last run verify task.
	Verification *Verification `json:"verification"`
	// Fingerprint of encryption key.
	Fingerprint string `json:"fingerprint"`
	// List of contained archive files.
	Files []File `json:"files"`
	// Overall snapshot size (sum of all archive sizes).
	Size int64 `json:"size"`
	// The owner of the backup group.
	Owner string `json:"owner"`
	// Whether the snapshot is protected from pruning.
	Protected bool `json:"protected"`
}

// File is basic information about an archive file inside a backup snapshot.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (BackupContent)
type File struct {
	// Name of the archive file.
	Name string `json:"filename"`
	// Whether the file is encrypted or signed: none, encrypt or sign-only.
	CryptMode string `json:"crypt-mode"`
	// Archive size (from backup manifest).
	Size int64 `json:"size"`
}

// Verification is the result of a verify task.
//
// Upstream: proxmox pbs-api-types/src/datastore.rs (SnapshotVerifyState)
type Verification struct {
	// UPID of the verify task.
	UPID string `json:"upid"`
	// State of the verification: ok or failed.
	State string `json:"state"`
}

// StatusParams holds the parameters of DatastoreService.Status.
type StatusParams struct {
	// Include additional information like snapshot counts and GC status.
	Verbose bool `json:"verbose,omitzero"`
}

// SnapshotsParams holds the parameters of DatastoreService.Snapshots.
type SnapshotsParams struct {
	// Namespace. The root namespace if empty.
	Namespace string `json:"ns,omitzero"`
	// Backup type: vm, ct or host.
	Type string `json:"backup-type,omitzero"`
	// Backup ID.
	ID string `json:"backup-id,omitzero"`
}

// List lists the accessible datastores.
//
//	GET /admin/datastore
//
// Permissions: Anybody. Only accessible datastores are listed.
//
// Upstream: proxmox-backup src/api2/admin/datastore.rs (get_datastore_list)
func (s *DatastoreService) List(ctx context.Context) ([]Datastore, error) {
	return api.Call[[]Datastore](ctx, s.api, "GET /admin/datastore", nil)
}

// Status gets the status of a datastore.
//
//	GET /admin/datastore/{store}/status
//
// Permissions: Requires on /datastore/{store} either DATASTORE_AUDIT or DATASTORE_BACKUP for the full
// statistics. Counts of accessible groups are always returned, if any.
//
// Upstream: proxmox-backup src/api2/admin/datastore.rs (status)
func (s *DatastoreService) Status(ctx context.Context, store string, params StatusParams) (DatastoreStatus, error) {
	return api.Call[DatastoreStatus](ctx, s.api, "GET /admin/datastore/{store}/status", params, store)
}

// Snapshots lists the backup snapshots in a datastore.
//
//	GET /admin/datastore/{store}/snapshots
//
// Permissions: Requires on /datastore/{store}[/{namespace}] either DATASTORE_AUDIT for any or DATASTORE_BACKUP
// and being the owner of the group.
//
// Upstream: proxmox-backup src/api2/admin/datastore.rs (list_snapshots)
func (s *DatastoreService) Snapshots(ctx context.Context, store string, params SnapshotsParams) ([]Snapshot, error) {
	return api.Call[[]Snapshot](ctx, s.api, "GET /admin/datastore/{store}/snapshots", params, store)
}
