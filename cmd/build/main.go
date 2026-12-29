// Command build cross-compiles standalone executables for Mac and Windows.
// Run from the repository root: go run ./cmd/build
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	updateBundled := flag.Bool("update-bundled", false, "refresh the checked-in executables in the repository root")
	flag.Parse()
	if err := buildExecutables(*updateBundled); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func buildExecutables(updateBundled bool) error {
	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("run this command from the repository root: %w", err)
	}
	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}
	for _, target := range []struct{ os, arch, bundledName string }{
		{"darwin", "arm64", "deck_pic_generator"},
		{"darwin", "amd64", "deck_pic_generator_intel"},
		{"windows", "amd64", "deck_pic_generator.exe"},
		{"windows", "arm64", "deck_pic_generator_arm64.exe"},
	} {
		name := "deck_pic_generator-" + target.os + "-" + target.arch
		if target.os == "windows" {
			name += ".exe"
		}
		binary := filepath.Join("dist", name)
		if updateBundled {
			binary = target.bundledName
		}
		build := exec.Command("go", "build", "-trimpath", "-o", binary, ".")
		build.Env = buildEnvironment(os.Environ(), target.os, target.arch)
		build.Stdout, build.Stderr = os.Stdout, os.Stderr
		if err := build.Run(); err != nil {
			return fmt.Errorf("build %s: %w", name, err)
		}
		fmt.Println("Created", binary)
	}
	return nil
}

func buildEnvironment(environment []string, targetOS, arch string) []string {
	var result []string
	for _, entry := range environment {
		key := strings.ToUpper(strings.SplitN(entry, "=", 2)[0])
		if key != "GOOS" && key != "GOARCH" && key != "CGO_ENABLED" {
			result = append(result, entry)
		}
	}
	return append(result, "GOOS="+targetOS, "GOARCH="+arch, "CGO_ENABLED=0")
}
