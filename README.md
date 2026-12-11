# go-proxmox

A Go SDK for the Proxmox VE (PVE) and Proxmox Backup Server (PBS) APIs.

## Reference versions

This SDK was written by reading the code in the official Proxmox repositories. **It is based on the commits in the tables below.** For PVE, the reference is the latest ISO on the [official download page](https://www.proxmox.com/en/downloads). For PBS, it is the latest 4.2 version. If you change the reference versions, update these tables as well.

You can clone each repository from `https://git.proxmox.com/git/<repository>.git`.

### PVE 9.3.1 (ISO 9.3-1)

The PVE repositories have no tags. Instead, the reference is the commit made for each version bump, such as `bump version to 9.3.1`.

| Repository | Package | Version | Commit date | Commit | Used for |
|---|---|---|---|---|---|
| [`pve-manager`](https://github.com/proxmox/pve-manager) | `pve-manager` | 9.3.1 | 2026-11-25 | [`4cbab754a7da645d3da52ceb5f5276f03d38a126`](https://github.com/proxmox/pve-manager/commit/4cbab754a7da645d3da52ceb5f5276f03d38a126) | Node API |
| [`qemu-server`](https://github.com/proxmox/qemu-server) | `qemu-server` | 9.2.24 | 2026-11-25 | [`2f13e34784c5e0fee0df5d7e9669e732f57ef359`](https://github.com/proxmox/qemu-server/commit/2f13e34784c5e0fee0df5d7e9669e732f57ef359) | VM API |
| [`pve-storage`](https://github.com/proxmox/pve-storage) | `libpve-storage-perl` | 9.1.26 | 2026-11-25 | [`3ac027fd9fcd8fdfe6bb3acb1e4b58e8cd1cfde8`](https://github.com/proxmox/pve-storage/commit/3ac027fd9fcd8fdfe6bb3acb1e4b58e8cd1cfde8) | Storage API |
| [`pve-guest-common`](https://github.com/proxmox/pve-guest-common) | `libpve-guest-common-perl` | 6.0.15 | 2026-11-24 | [`17c2695a747051d10641392c3608046046197d13`](https://github.com/proxmox/pve-guest-common/commit/17c2695a747051d10641392c3608046046197d13) | VM configuration |
| [`pve-ha-manager`](https://github.com/proxmox/pve-ha-manager) | `pve-ha-manager` | 5.2.8 | 2026-11-24 | [`c86bca477f4e10763c470526ca33f8e2d656593b`](https://github.com/proxmox/pve-ha-manager/commit/c86bca477f4e10763c470526ca33f8e2d656593b) | HA status of VMs |
| [`pve-common`](https://github.com/proxmox/pve-common) | `libpve-common-perl` | 9.2.15 | 2026-11-23 | [`54925b0ac565c164355f154b7f97d9cc031005cc`](https://github.com/proxmox/pve-common/commit/54925b0ac565c164355f154b7f97d9cc031005cc) | CPU and memory information |
| [`pve-http-server`](https://github.com/proxmox/pve-http-server) | `libpve-http-server-perl` | 6.0.7 | 2026-11-05 | [`3d0d58d940d42bce4e5a5020e1f1b776cc437ec5`](https://github.com/proxmox/pve-http-server/commit/3d0d58d940d42bce4e5a5020e1f1b776cc437ec5) | Authentication, request and error formats |

### PBS 4.2.15

| Repository | Version | Tag | Commit date | Commit | Used for |
|---|---|---|---|---|---|
| `proxmox-backup` | 4.2.15 | `v4.2.15` | 2026-12-01 | `bce28e9fd61111e422ce8c78da06405db5b387b1` | Datastore API |
| [`proxmox`](https://github.com/proxmox/proxmox-rs) | `pbs-api-types` 1.0.23 | None | 2026-11-15 | [`bd4449f2476c202a4334dae0220f4a5b89b636bc`](https://github.com/proxmox/proxmox-rs/commit/bd4449f2476c202a4334dae0220f4a5b89b636bc) | Response structs, authentication, error format |

### How to find the reference versions

In PVE, each repository has its own version. The official Proxmox wiki lists the versions that make up PVE 9.3.1.

1. Open the [PVE 9.3 section of the wiki's Downloads page](https://pve.proxmox.com/wiki/Downloads#Update_a_running_Proxmox_Virtual_Environment_9_to_latest_9.3).
2. Scroll down to the package list that starts with `pveversion -v`. Find the package names from the table above; the version is next to each name.

   ```
   pve-manager: 9.3.1 (running version: 9.3.1/4cbab754a7da645d)
   libpve-storage-perl: 9.1.26
   qemu-server: 9.2.24
   ```

3. Clone the repository and find the commit for that version. For example, for `qemu-server` 9.2.24:

   ```sh
   git clone https://git.proxmox.com/git/qemu-server.git
   cd qemu-server
   git log --grep 'bump version to 9.2.24$'
   ```

The wiki has no such list for PBS, so check the `proxmox-backup` repository instead. The version of `pbs-api-types` is in `Cargo.toml`.

```sh
git clone https://git.proxmox.com/git/proxmox-backup.git
cd proxmox-backup
git log -1 --grep '^bump version to 4.2'            # latest 4.2 version
git show v4.2.15:Cargo.toml | grep '^pbs-api-types ='
```

### Updating to a new version

1. Find the commits of the new version as described above.
2. Review the code that changed between the commits in the tables and the new commits. The files to review are listed under `Upstream` in the comments of the functions and response structs.

   ```sh
   git diff <current-commit> <new-commit> -- <file>
   ```

3. Update the SDK, change the versions in the tables above and in `internal/openapi/main.go`, then run `make check`.

## Usage

```sh
go get github.com/gsyun97/go-proxmox
```

```go
import "github.com/gsyun97/go-proxmox/pve"

client := pve.NewClient("https://pve1:8006", "root@pam!sdk=SECRET")

vms, err := client.VM.List(ctx, "pve1")
upid, err := client.VM.Start(ctx, "pve1", 100)
```

PBS uses port 8007, and its tokens have `:` instead of `=` before the secret.

```go
import "github.com/gsyun97/go-proxmox/pbs"

client := pbs.NewClient("https://pbs1:8007", "root@pam!sdk:SECRET")

snapshots, err := client.Datastore.Snapshots(ctx, "store1", pbs.SnapshotsParams{})
```

- **Tasks**: Functions that change a VM, such as `Start` or `Create`, only start a task and return its ID (UPID). It is up to the caller to check whether the task has finished.
- **Errors**: A `*pve.Error` or `*pbs.Error` means that the server rejected the request or failed to process it. A `*pve.ResponseError` or `*pbs.ResponseError` means that the request succeeded but the response could not be read, so do not send the request again.
- **Certificates**: The certificates that PVE and PBS create by default are not publicly trusted, so connections fail. Use `WithHTTPClient` to pass an `http.Client` that is configured to trust the certificate.
- **APIs without a function yet**: Call them with `client.Call`.

## Development

You need Go 1.27.4 or later and `make`. Run the commands below from the project root. After changing the code, run `make fmt` and `make check` before you commit.

| Command | Description |
|---|---|
| `make` | List the available commands |
| `make check` | Run `make vet` and `make test` |
| `make fmt` | Format the code |
| `make vet` | Check the formatting and look for common mistakes |
| `make test` | Run the tests. No server is needed |
| `make test-race` | Run the tests and also look for race conditions. Requires a C compiler such as `gcc` |
| `make test-live` | Check the SDK [against real servers](#testing-against-real-servers) |
| `make openapi` | Generate the [API documentation](#api-documentation) |
| `make clean` | Delete the generated API documentation |

### API documentation

`make openapi` generates OpenAPI 3.0 documents of the APIs covered by the SDK from the Go code and its comments. The `openapi/` folder is not committed, so run the command again whenever the code changes.

| File | Purpose |
|---|---|
| `openapi/pve.html`, `openapi/pbs.html` | Open in a browser to read the documentation. Requires an internet connection to load Swagger UI |
| `openapi/pve.json`, `openapi/pbs.json` | Import into tools such as Postman |

### Testing against real servers

`make test-live` checks that the response structs match the responses of real servers. It only reads and changes nothing. Pass the address and an API token of each server; a server that is not passed is skipped.

```sh
PVE_URL=https://pve1:8006 PVE_TOKEN='root@pam!sdk=SECRET' PVE_INSECURE=1 \
PBS_URL=https://pbs1:8007 PBS_TOKEN='root@pam!sdk:SECRET' PBS_INSECURE=1 \
make test-live
```

`PVE_INSECURE=1` and `PBS_INSECURE=1` skip verification of the server's certificate. Leave them out if the certificate is trusted.

### Project structure

| Folder | Contents |
|---|---|
| `pve/` | PVE API, with one file per resource (`vm.go`, `node.go`, `storage.go`) |
| `pbs/` | PBS API |
| `internal/api/` | Shared code: HTTP transport and error handling |
| `internal/openapi/` | Code that generates the API documentation |

## Why not use a code generator?

PVE ships its API schema in a file called `apidoc.js`, but the response formats in it are not reliable:

- **Response declarations are separate from the actual code.** PVE is written in Perl, and its functions build and return data regardless of the response format in the schema. For example, according to the schema, `GET /nodes/{node}/network/{iface}` returns three fields, but it actually returns the [full configuration of the network interface](https://github.com/proxmox/pve-manager/blob/4cbab754a7da645d3da52ceb5f5276f03d38a126/PVE/API2/Network.pm#L903-L942).
- **Nothing checks whether the two differ.** PVE checks requests against the schema, but not API responses. Response checks were [turned off by default in 2021](https://github.com/proxmox/pve-common/commit/1b44e6fe0f8eefbfc541470fb4bffb56eab074da) because they were slow and had not been helpful.

Since every response has to be checked against the PVE code by hand anyway, a generator would not save any work.

### Related forum posts

Replies from Proxmox staff:

- [2018](https://forum.proxmox.com/threads/about-the-proxmox-ve-api-documentation.45189/post-215513): "all parameters are well documented, but returned data is not fully documented"
- [2017](https://forum.proxmox.com/threads/api-questions.37581/post-184859): When a user who was trying to generate a Go client asked why response information was missing: "most calls miss that info"
- [2020, in German](https://forum.proxmox.com/threads/proxmox-api.72391/post-323681): Some APIs do not have a fully defined response format, and the response may vary depending on the situation.

Problems reported by users:

- [2020](https://forum.proxmox.com/threads/small-bug-in-proxmox-api-docs.73890/post-338281): A user generated a TypeScript client from the schema, and fields missing from the schema were missing from the client as well.
- [2020](https://forum.proxmox.com/threads/about-api-documentation-and-stability.78094/post-346328): The API returned more fields than documented, and a user asked whether it was safe to use the undocumented ones.
