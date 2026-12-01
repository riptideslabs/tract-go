// Command modcheck writes a GOPROXY directory serving go.riptides.io/tract at
// a version, zipped from a git revision the way the Go module proxy does, so a
// consumer module can be built against exactly what a tag will publish.
//
//	go run ./tools/modcheck -repo . -rev HEAD -version v0.1.0 -out /tmp/proxy
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

const modulePath = "go.riptides.io/tract"

func main() {
	repo := flag.String("repo", ".", "git repository root")
	rev := flag.String("rev", "HEAD", "git revision to zip")
	version := flag.String("version", "", "module version, e.g. v0.1.0")
	out := flag.String("out", "", "GOPROXY directory to write")
	flag.Parse()
	if *version == "" || *out == "" {
		log.Fatal("-version and -out are required")
	}
	mv := module.Version{Path: modulePath, Version: *version}
	dir := filepath.Join(*out, modulePath, "@v")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	var z bytes.Buffer
	if err := zip.CreateFromVCS(&z, mv, *repo, *rev, ""); err != nil {
		log.Fatal(err)
	}
	gomod, err := os.ReadFile(filepath.Join(*repo, "go.mod"))
	if err != nil {
		log.Fatal(err)
	}
	info, _ := json.Marshal(map[string]any{"Version": *version, "Time": time.Now().UTC()})
	for name, data := range map[string][]byte{
		*version + ".zip":  z.Bytes(),
		*version + ".mod":  gomod,
		*version + ".info": info,
		"list":             []byte(*version + "\n"),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("%s@%s: %d byte module zip\n", modulePath, *version, z.Len())
}
