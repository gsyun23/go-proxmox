package pve

import (
	"context"
	"encoding/json/jsontext"

	"github.com/gsyun97/go-proxmox/internal/api"
)

// VMService manages virtual machines.
//
// Methods that change a VM only start a task and return its UPID (unique task ID).
// They do not wait for the task to finish, so a nil error does not mean that the task succeeded.
type VMService struct{ api *api.Client }

// VM is a virtual machine in the list of a node.
//
// Upstream: qemu-server src/PVE/QemuServer.pm (vmstatus)
type VM struct {
	// The (unique) ID of the VM.
	ID int `json:"vmid"`
	// VM (host)name.
	Name string `json:"name"`
	// QEMU process status: stopped or running.
	Status string `json:"status"`
	// Determines if the guest is a template.
	Template bool `json:"template"`
	// The current configured tags, if any.
	Tags string `json:"tags"`
	// The current config lock, if any.
	Lock string `json:"lock"`
	// PID of the QEMU process, if the VM is running.
	PID int `json:"pid"`
	// Uptime in seconds.
	Uptime int64 `json:"uptime"`
	// Current CPU usage, as a fraction of all CPUs of the VM (0 to 1).
	CPU float64 `json:"cpu"`
	// Maximum usable CPUs.
	CPUs int `json:"cpus"`
	// Currently used memory in bytes. Does not take into account kernel same-page merging (KSM).
	// Uses information from ballooning when available.
	Mem int64 `json:"mem"`
	// Current memory usage on the host. Does not take into account kernel same-page merging (KSM).
	MemHost int64 `json:"memhost"`
	// Maximum memory in bytes.
	MaxMem int64 `json:"maxmem"`
	// Minimum memory in bytes when ballooning is used. Not in the official API schema.
	BalloonMin int64 `json:"balloon_min"`
	// Memory shares for auto-ballooning. Not in the official API schema.
	Shares int `json:"shares"`
	// Always 0, because no information is available. Not in the official API schema.
	Disk int64 `json:"disk"`
	// Root disk size in bytes.
	MaxDisk int64 `json:"maxdisk"`
	// The amount of traffic in bytes that was sent to the guest over the network since it was started.
	NetIn int64 `json:"netin"`
	// The amount of traffic in bytes that was sent from the guest over the network since it was started.
	NetOut int64 `json:"netout"`
	// Guest has serial device configured.
	Serial bool `json:"serial"`
	// CPU Some pressure stall average over the last 10 seconds.
	PressureCPUSome float64 `json:"pressurecpusome"`
	// CPU Full pressure stall average over the last 10 seconds.
	PressureCPUFull float64 `json:"pressurecpufull"`
	// IO Some pressure stall average over the last 10 seconds.
	PressureIOSome float64 `json:"pressureiosome"`
	// IO Full pressure stall average over the last 10 seconds.
	PressureIOFull float64 `json:"pressureiofull"`
	// Memory Some pressure stall average over the last 10 seconds.
	PressureMemorySome float64 `json:"pressurememorysome"`
	// Memory Full pressure stall average over the last 10 seconds.
	PressureMemoryFull float64 `json:"pressurememoryfull"`
}

// VMStatus is the detailed status of a virtual machine.
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_status), src/PVE/QemuServer.pm (vmstatus)
type VMStatus struct {
	VM
	// VM run state from the 'query-status' QMP monitor command.
	QMPStatus string `json:"qmpstatus"`
	// The currently running machine type (if running).
	RunningMachine string `json:"running-machine"`
	// The QEMU version the VM is currently using (if running).
	RunningQEMU string `json:"running-qemu"`
	// The amount of bytes the guest read from its block devices since the guest was started.
	// (Note: This info is not available for all storage types.)
	DiskRead int64 `json:"diskread"`
	// The amount of bytes the guest wrote to its block devices since the guest was started.
	// (Note: This info is not available for all storage types.)
	DiskWrite int64 `json:"diskwrite"`
	// Memory in bytes currently assigned by the balloon device. Not in the official API schema.
	Balloon int64 `json:"balloon"`
	// Free memory in bytes reported by the guest. Not in the official API schema.
	FreeMem int64 `json:"freemem"`
	// Traffic per network device on the host, such as tap100i0. Not in the official API schema.
	NICs map[string]VMNIC `json:"nics"`
	// HA manager service status.
	HA VMHA `json:"ha"`
	// QEMU Guest Agent is enabled in config.
	Agent bool `json:"agent"`
	// QEMU VGA configuration supports spice.
	Spice bool `json:"spice"`
	// Enable a specific clipboard. If not set, depending on the display type the SPICE one will be added.
	Clipboard string `json:"clipboard"`
	// Random identifier of the guest, kept across restores and migrations and independent of the VMID.
	UID string `json:"uid"`
	// Raw result of the 'query-balloon' QMP command. Not in the official API schema.
	BalloonInfo jsontext.Value `json:"ballooninfo"`
	// Raw result of the 'query-blockstats' QMP command, per drive. Not in the official API schema.
	BlockStat jsontext.Value `json:"blockstat"`
	// Raw result of the 'query-proxmox-support' QMP command. Not in the official API schema.
	ProxmoxSupport jsontext.Value `json:"proxmox-support"`
}

// VMNIC is the traffic of one network device of a virtual machine.
//
// Upstream: qemu-server src/PVE/QemuServer.pm (vmstatus)
type VMNIC struct {
	// Bytes sent to the guest. Not in the official API schema.
	In int64 `json:"netin"`
	// Bytes sent from the guest. Not in the official API schema.
	Out int64 `json:"netout"`
}

// VMHA is the HA manager service status of a virtual machine.
//
// Upstream: pve-ha-manager src/PVE/HA/Config.pm (get_service_status)
type VMHA struct {
	// Whether the VM is managed by the HA manager. Not in the official API schema.
	Managed bool `json:"managed"`
	// State of the HA service, if managed. Not in the official API schema.
	State string `json:"state"`
}

// VMConfig is the configuration of a virtual machine.
//
// Only commonly used options have a field. All others, such as net0 or scsi0, are in Options.
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_config), src/PVE/QemuServer.pm (parse_vm_config)
type VMConfig struct {
	// Set a name for the VM. Only used on the configuration web interface.
	Name string `json:"name,omitzero"`
	// Description for the VM. Shown in the web-interface VM's summary.
	// This is saved as comment inside the configuration file.
	Description string `json:"description,omitzero"`
	// Tags of the VM. This is only meta information.
	Tags string `json:"tags,omitzero"`
	// The number of cores per socket.
	Cores int `json:"cores,omitzero"`
	// The number of CPU sockets.
	Sockets int `json:"sockets,omitzero"`
	// Emulated CPU type.
	CPU string `json:"cpu,omitzero"`
	// Memory properties. The plain form is the size in MiB, such as "4096".
	Memory string `json:"memory,omitzero"`
	// Specify guest operating system.
	// One of other, wxp, w2k, w2k3, w2k8, wvista, win7, win8, win10, win11, l24, l26, solaris.
	OSType string `json:"ostype,omitzero"`
	// Select BIOS implementation: seabios or ovmf.
	BIOS string `json:"bios,omitzero"`
	// Specify the QEMU machine.
	Machine string `json:"machine,omitzero"`
	// Specify guest boot order with the 'order=' sub-property, such as order=scsi0;net0.
	// Usage with no key or 'legacy=' is deprecated.
	Boot string `json:"boot,omitzero"`
	// SCSI controller model.
	// One of lsi, lsi53c810, virtio-scsi-pci, virtio-scsi-single, megasas, pvscsi.
	SCSIHW string `json:"scsihw,omitzero"`
	// Enable/disable communication with the QEMU Guest Agent and its properties.
	Agent string `json:"agent,omitzero"`
	// Specifies whether a VM will be started during system bootup.
	OnBoot *bool `json:"onboot,omitzero"`
	// Sets the protection flag of the VM. This will disable the remove VM and remove disk operations.
	Protection *bool `json:"protection,omitzero"`
	// Enable/disable Template.
	Template *bool `json:"template,omitzero"`
	// SHA1 digest of the configuration file. When updating, prevents changes if the current configuration
	// file has a different digest. Not accepted when creating a VM.
	Digest string `json:"digest,omitzero"`

	// All other options, by their official name, such as net0, scsi0 or balloon.
	// They are listed on https://pve.proxmox.com/pve-docs/qm.conf.5.html.
	// The value of sshkeys must be URL-encoded.
	Options map[string]string `json:",embed"`
}

// VMCreate holds the parameters of VMService.Create.
//
// Do not pass the result of VMService.Config as it is. It has options that PVE does not accept here.
type VMCreate struct {
	// The (unique) ID of the VM.
	ID int `json:"vmid"`
	// Default storage.
	Storage string `json:"storage,omitzero"`
	// Add the VM to the specified pool.
	Pool string `json:"pool,omitzero"`
	// Start VM after it was created successfully.
	Start bool `json:"start,omitzero"`
	VMConfig
}

// VMUpdate holds the parameters of VMService.Update. Set only the options to change.
type VMUpdate struct {
	// A list of settings you want to delete, separated by commas.
	Delete string `json:"delete,omitzero"`
	VMConfig
}

// VMDelete holds the parameters of VMService.Delete.
type VMDelete struct {
	// Remove VMID from configurations, like backup & replication jobs and HA.
	Purge bool `json:"purge,omitzero"`
	// If set, destroy additionally all disks not referenced in the config but with a matching VMID
	// from all enabled storages.
	DestroyUnreferencedDisks bool `json:"destroy-unreferenced-disks,omitzero"`
}

// VMShutdown holds the parameters of VMService.Shutdown.
type VMShutdown struct {
	// Maximum time to wait for the VM to shut down, in seconds.
	Timeout int `json:"timeout,omitzero"`
	// Stop the VM forcibly if it fails to shut down in time.
	ForceStop bool `json:"forceStop,omitzero"`
}

// VMClone holds the parameters of VMService.Clone.
type VMClone struct {
	// VMID for the clone.
	NewID int `json:"newid"`
	// Set a name for the new VM.
	Name string `json:"name,omitzero"`
	// Description for the new VM.
	Description string `json:"description,omitzero"`
	// Create a full copy of all disks. This is always done when you clone a normal VM.
	// For VM templates, we try to create a linked clone by default.
	Full bool `json:"full,omitzero"`
	// Target node. Only allowed if the original VM is on shared storage.
	Target string `json:"target,omitzero"`
	// Target storage for full clone.
	Storage string `json:"storage,omitzero"`
	// Target disk format: raw, qcow2 or vmdk. Only valid for full clone. If the target storage does not
	// support the format, the storage's default format is used instead.
	Format string `json:"format,omitzero"`
	// Add the new VM to the specified pool.
	Pool string `json:"pool,omitzero"`
	// Name of the snapshot to clone. If empty, the current state is cloned.
	Snapshot string `json:"snapname,omitzero"`
}

// VMMigrate holds the parameters of VMService.Migrate.
type VMMigrate struct {
	// Target node.
	Target string `json:"target"`
	// Use online/live migration if VM is running. Ignored if VM is stopped.
	Online bool `json:"online,omitzero"`
	// Enable live storage migration for local disks.
	WithLocalDisks bool `json:"with-local-disks,omitzero"`
	// Mapping from source to target storages. Providing only a single storage ID maps all source storages
	// to that storage. Providing the special value '1' will map each source storage to itself.
	TargetStorage string `json:"targetstorage,omitzero"`
}

// Snapshot is a snapshot of a virtual machine.
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (snapshot_list)
type Snapshot struct {
	// Snapshot identifier. Value 'current' identifies the current VM.
	Name string `json:"name"`
	// Snapshot description.
	Description string `json:"description"`
	// Parent snapshot identifier.
	Parent string `json:"parent"`
	// Snapshot creation time, in seconds since the UNIX epoch.
	Created int64 `json:"snaptime"`
	// Whether the snapshot includes the RAM of the VM.
	VMState bool `json:"vmstate"`
	// Set to prepare or delete while the snapshot is being created or deleted. Not in the official API schema.
	State string `json:"snapstate"`
	// Whether the VM is running. Only set for 'current'. Not in the official API schema.
	Running bool `json:"running"`
	// SHA1 digest of the configuration file. Only set for 'current'. Not in the official API schema.
	Digest string `json:"digest"`
}

// SnapshotCreate holds the parameters of VMService.CreateSnapshot.
type SnapshotCreate struct {
	// The name of the snapshot.
	Name string `json:"snapname"`
	// A textual description or comment.
	Description string `json:"description,omitzero"`
	// Include the RAM of the VM in the snapshot.
	VMState bool `json:"vmstate,omitzero"`
}

// List lists the virtual machines of a node.
//
//	GET /nodes/{node}/qemu
//
// Permissions: Only list VMs where you have VM.Audit permissions on /vms/<vmid>.
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vmlist)
func (s *VMService) List(ctx context.Context, node string) ([]VM, error) {
	return api.Call[[]VM](ctx, s.api, "GET /nodes/{node}/qemu", nil, node)
}

// Status gets the status of a virtual machine.
//
//	GET /nodes/{node}/qemu/{vmid}/status/current
//
// Permissions: VM.Audit on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_status)
func (s *VMService) Status(ctx context.Context, node string, vmid int) (VMStatus, error) {
	return api.Call[VMStatus](ctx, s.api, "GET /nodes/{node}/qemu/{vmid}/status/current", nil, node, vmid)
}

// Config gets the virtual machine configuration with pending configuration changes applied.
//
//	GET /nodes/{node}/qemu/{vmid}/config
//
// Permissions: VM.Audit on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_config)
func (s *VMService) Config(ctx context.Context, node string, vmid int) (VMConfig, error) {
	return api.Call[VMConfig](ctx, s.api, "GET /nodes/{node}/qemu/{vmid}/config", nil, node, vmid)
}

// Create creates or restores a virtual machine.
//
//	POST /nodes/{node}/qemu
//
// Permissions: You need 'VM.Allocate' permissions on /vms/{vmid} or on the VM pool /pool/{pool}. For restore
// (option 'archive'), it is enough if the user has 'VM.Backup' permission and the VM already exists. If you
// create disks you need 'Datastore.AllocateSpace' on any used storage. If you use a bridge/vlan, you need
// 'SDN.Use' on any used bridge/vlan.
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (create_vm)
func (s *VMService) Create(ctx context.Context, node string, params VMCreate) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu", params, node)
}

// Update sets virtual machine options (asynchronous API).
//
//	POST /nodes/{node}/qemu/{vmid}/config
//
// Permissions: Any of VM.Config.Disk, VM.Config.CDROM, VM.Config.CPU, VM.Config.Memory, VM.Config.Network,
// VM.Config.HWType, VM.Config.Options, VM.Config.Cloudinit on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (update_vm_async)
func (s *VMService) Update(ctx context.Context, node string, vmid int, params VMUpdate) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/config", params, node, vmid)
}

// Delete destroys the VM and all used/owned volumes. Removes any VM specific permissions and firewall rules.
//
//	DELETE /nodes/{node}/qemu/{vmid}
//
// Permissions: VM.Allocate on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (destroy_vm)
func (s *VMService) Delete(ctx context.Context, node string, vmid int, params VMDelete) (upid string, err error) {
	return api.Call[string](ctx, s.api, "DELETE /nodes/{node}/qemu/{vmid}", params, node, vmid)
}

// Start starts the virtual machine.
//
//	POST /nodes/{node}/qemu/{vmid}/status/start
//
// Permissions: VM.PowerMgmt on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_start)
func (s *VMService) Start(ctx context.Context, node string, vmid int) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/status/start", nil, node, vmid)
}

// Stop stops the virtual machine. The qemu process will exit immediately. This is akin to pulling the power
// plug of a running computer and may damage the VM data.
//
//	POST /nodes/{node}/qemu/{vmid}/status/stop
//
// Permissions: VM.PowerMgmt on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_stop)
func (s *VMService) Stop(ctx context.Context, node string, vmid int) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/status/stop", nil, node, vmid)
}

// Shutdown shuts down the virtual machine. This is similar to pressing the power button on a physical machine.
// This will send an ACPI event for the guest OS, which should then proceed to a clean shutdown.
//
//	POST /nodes/{node}/qemu/{vmid}/status/shutdown
//
// Permissions: VM.PowerMgmt on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_shutdown)
func (s *VMService) Shutdown(ctx context.Context, node string, vmid int, params VMShutdown) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/status/shutdown", params, node, vmid)
}

// Reboot reboots the VM by shutting it down, and starting it again. Applies pending changes.
//
//	POST /nodes/{node}/qemu/{vmid}/status/reboot
//
// Permissions: VM.PowerMgmt on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (vm_reboot)
func (s *VMService) Reboot(ctx context.Context, node string, vmid int) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/status/reboot", nil, node, vmid)
}

// Clone creates a copy of a virtual machine or template.
//
//	POST /nodes/{node}/qemu/{vmid}/clone
//
// Permissions: You need 'VM.Clone' permissions on /vms/{vmid}, and 'VM.Allocate' permissions on /vms/{newid}
// (or on the VM pool /pool/{pool}). You also need 'Datastore.AllocateSpace' on any used storage and 'SDN.Use'
// on any used bridge/vnet.
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (clone_vm)
func (s *VMService) Clone(ctx context.Context, node string, vmid int, params VMClone) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/clone", params, node, vmid)
}

// Migrate migrates the virtual machine. Creates a new migration task.
//
//	POST /nodes/{node}/qemu/{vmid}/migrate
//
// Permissions: VM.Migrate on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (migrate_vm)
func (s *VMService) Migrate(ctx context.Context, node string, vmid int, params VMMigrate) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/migrate", params, node, vmid)
}

// Snapshots lists all snapshots of a VM.
//
//	GET /nodes/{node}/qemu/{vmid}/snapshot
//
// Permissions: VM.Audit on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (snapshot_list)
func (s *VMService) Snapshots(ctx context.Context, node string, vmid int) ([]Snapshot, error) {
	return api.Call[[]Snapshot](ctx, s.api, "GET /nodes/{node}/qemu/{vmid}/snapshot", nil, node, vmid)
}

// CreateSnapshot creates a snapshot of a VM.
//
//	POST /nodes/{node}/qemu/{vmid}/snapshot
//
// Permissions: VM.Snapshot on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (snapshot)
func (s *VMService) CreateSnapshot(ctx context.Context, node string, vmid int, params SnapshotCreate) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/snapshot", params, node, vmid)
}

// DeleteSnapshot deletes a VM snapshot.
//
//	DELETE /nodes/{node}/qemu/{vmid}/snapshot/{snapname}
//
// Permissions: VM.Snapshot on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (delsnapshot)
func (s *VMService) DeleteSnapshot(ctx context.Context, node string, vmid int, snapname string) (upid string, err error) {
	return api.Call[string](ctx, s.api, "DELETE /nodes/{node}/qemu/{vmid}/snapshot/{snapname}", nil, node, vmid, snapname)
}

// RollbackSnapshot rolls back a VM to the specified snapshot.
//
//	POST /nodes/{node}/qemu/{vmid}/snapshot/{snapname}/rollback
//
// Permissions: Any of VM.Snapshot, VM.Snapshot.Rollback on /vms/{vmid}
//
// Upstream: qemu-server src/PVE/API2/Qemu.pm (rollback)
func (s *VMService) RollbackSnapshot(ctx context.Context, node string, vmid int, snapname string) (upid string, err error) {
	return api.Call[string](ctx, s.api, "POST /nodes/{node}/qemu/{vmid}/snapshot/{snapname}/rollback", nil, node, vmid, snapname)
}
