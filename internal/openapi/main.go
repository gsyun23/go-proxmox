// Command openapi generates OpenAPI documents from the Go code of the pve and pbs packages.
// Run it from the project root with make openapi.
package main

import (
	"fmt"
	"log"
	"os"
)

var products = []product{
	{
		dir:     "pve",
		name:    "Proxmox VE",
		version: "9.3.1",
		server:  "https://{host}:8006/api2/json",
		token:   "PVEAPIToken=USER@REALM!TOKENID=SECRET",
		note: "Booleans are 0 or 1. PVE is written in Perl and may send a number as a string or a string as a number, " +
			"such as \"100\" instead of 100.",
		boolean: object{{"type", "integer"}, {"enum", []int{0, 1}}},
		errors: content(object{{"type", "object"}, {"properties", object{
			{"message", object{{"type", "string"}, {"description", "Why the request was rejected or failed."}}},
			{"errors", object{{"type", "object"}, {"additionalProperties", object{{"type", "string"}}},
				{"description", "The invalid parameters, and why each is invalid."}}},
		}}}),
		path: map[string]string{
			"node":     "The cluster node name.",
			"vmid":     "The (unique) ID of the VM.",
			"storage":  "The storage identifier.",
			"snapname": "The name of the snapshot.",
		},
	},
	{
		dir:     "pbs",
		name:    "Proxmox Backup Server",
		version: "4.2.15",
		server:  "https://{host}:8007/api2/json",
		token:   "PBSAPIToken=USER@REALM!TOKENID:SECRET",
		boolean: object{{"type", "boolean"}},
		errors: object{{"text/plain", object{{"schema", object{{"type", "string"},
			{"description", "Plain text, although the Content-Type header says JSON."}}}}}},
		path: map[string]string{
			"store": "Datastore name.",
		},
	},
}

func main() {
	log.SetFlags(0)
	if err := os.MkdirAll("openapi", 0o755); err != nil {
		log.Fatal(err)
	}
	for _, p := range products {
		files, err := p.generate(".")
		if err != nil {
			log.Fatalf("%s: %v", p.dir, err)
		}
		for name, content := range files {
			if err := os.WriteFile(name, content, 0o644); err != nil {
				log.Fatal(err)
			}
			fmt.Println(name)
		}
	}
}
