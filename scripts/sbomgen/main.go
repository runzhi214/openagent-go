//go:build ignore

// sbomgen emits a minimal CycloneDX 1.4 SBOM for the current Go module graph.
// It uses only the standard library and `go list -m -json all`, so it works
// offline and needs no external toolchain.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type module struct {
	Path    string `json:"Path"`
	Version string `json:"Version"`
	Main    bool   `json:"Main"`
	Replace *struct {
		Path    string `json:"Path"`
		Version string `json:"Version"`
	} `json:"Replace"`
	Error *struct {
		Err string `json:"Err"`
	} `json:"Error"`
}

type component struct {
	Type    string `json:"type"`
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	PURL    string `json:"purl,omitempty"`
}

type cycloneDX struct {
	BOMFormat    string      `json:"bomFormat"`
	SpecVersion  string      `json:"specVersion"`
	SerialNumber string      `json:"serialNumber"`
	Version      int         `json:"version"`
	Metadata     metadata    `json:"metadata"`
	Components   []component `json:"components"`
}

type metadata struct {
	Timestamp string      `json:"timestamp"`
	Tools     []toolEntry `json:"tools"`
	Component component   `json:"component"`
}

type toolEntry struct {
	Vendor  string `json:"vendor"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

func main() {
	out := flag.String("out", "sbom.cdx.json", "output path")
	name := flag.String("name", "openagent", "root component name")
	version := flag.String("version", "dev", "root component version")
	binary := flag.String("binary", "", "optional built binary to hash into metadata properties")
	flag.Parse()

	cmd := exec.Command("go", "list", "-m", "-json", "all")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "sbomgen: go list failed: %v\n%s", err, stderr.String())
		os.Exit(1)
	}

	dec := json.NewDecoder(&stdout)
	var mods []module
	for dec.More() {
		var m module
		if err := dec.Decode(&m); err != nil {
			fmt.Fprintf(os.Stderr, "sbomgen: decode go list: %v\n", err)
			os.Exit(1)
		}
		if m.Error != nil {
			continue
		}
		mods = append(mods, m)
	}

	comps := make([]component, 0, len(mods))
	for _, m := range mods {
		path := m.Path
		ver := m.Version
		if m.Replace != nil && m.Replace.Path != "" {
			path = m.Replace.Path
			ver = m.Replace.Version
		}
		if path == "" || m.Main || strings.HasPrefix(path, "command-line-arguments") {
			continue
		}
		c := component{
			Type:    "library",
			Name:    path,
			Version: ver,
			PURL:    "pkg:golang/" + path + "@" + ver,
		}
		comps = append(comps, c)
	}

	sum := sha256.Sum256([]byte(*name + ":" + *version))
	serial := fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
	bom := cycloneDX{
		BOMFormat:    "CycloneDX",
		SpecVersion:  "1.4",
		SerialNumber: serial,
		Version:      1,
		Metadata: metadata{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Tools: []toolEntry{{
				Vendor:  "openagent-go",
				Name:    "sbomgen",
				Version: "1",
			}},
			Component: component{
				Type:    "application",
				Name:    *name,
				Version: *version,
			},
		},
		Components: comps,
	}
	if *binary != "" {
		if data, err := os.ReadFile(*binary); err == nil {
			sum := sha256.Sum256(data)
			bom.Metadata.Component.PURL = "pkg:generic/" + *name + "@" + *version + "?checksum=sha256:" + hex.EncodeToString(sum[:])
		}
	}

	data, err := json.MarshalIndent(bom, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "sbomgen: marshal: %v\n", err)
		os.Exit(1)
	}
	data = append(data, '\n')
	if err := os.WriteFile(*out, data, 0o600); err != nil {
		fmt.Fprintf(os.Stderr, "sbomgen: write %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Printf("SBOM written: %s (%d components)\n", *out, len(comps))
}
