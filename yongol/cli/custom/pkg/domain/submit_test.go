//ff:func feature=gate type=test
//ff:what Exercise manual submission and the export ratchet through the generated CLI.
package domain

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func TestGeneratedSubmit(t *testing.T) {
	dir := t.TempDir()
	artifacts := filepath.Join(dir, "artifacts")
	gen := exec.CommandContext(t.Context(), "yongl", "gen", "yongol", artifacts)
	gen.Dir = "../../../../.."
	if _, err := os.Stat(filepath.Join(gen.Dir, "yongol", "manifest.yaml")); os.IsNotExist(err) {
		t.Skip("run generator integration from the source checkout")
	}
	if log, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("gen: %v %s", err, log)
	}
	bin := filepath.Join(dir, "huma")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./cmd/huma")
	build.Dir = filepath.Join(artifacts, "backend")
	build.Env = append(os.Environ(), "GOWORK=off")
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, log)
	}
	for _, mode := range []string{"default", "file", "stdin", "gap"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, "hurl"), 0755); err != nil {
				t.Fatal(err)
			}
			for name, data := range map[string]string{
				"manifest.yaml":      "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: smoke}\nbackend: {lang: go}\ntesting: {hurl_dir: hurl}\n",
				"openapi.yaml":       "openapi: 3.0.3\ninfo: {title: smoke, version: '1'}\npaths:\n  /ping:\n    get:\n      operationId: ping\n      responses:\n        '200': {description: OK}\n",
				"ping.go":            "package smoke\nfunc ping() {}\n",
				"hurl/get_ping.hurl": "GET {{base_url}}/ping\nHTTP 200\n[Asserts]\njsonpath \"$.ok\" == true\n",
			} {
				if mode == "gap" && name == "openapi.yaml" {
					data += "        '404': {description: not found}\n"
				}
				if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			run := func(args ...string) {
				t.Helper()
				cmd := exec.CommandContext(t.Context(), bin, append(args, "--out", "out.jsonl")...)
				cmd.Dir = root
				input := "wrong-path"
				if mode == "stdin" {
					input = "hurl/get_ping.hurl\n"
				}
				cmd.Stdin = strings.NewReader(input)
				if log, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %v %s", args, err, log)
				}
			}
			run("scan", "openapi.yaml", ".")
			run("scan", "openapi.yaml", ".")
			path := filepath.Join(root, "session.json")
			s, err := quest.Load(path)
			if err != nil || len(s.Items) != 1 {
				t.Fatalf("scan: %v %+v", err, s)
			}
			args := []string{"submit", "--key", s.Items[0].Key}
			switch mode {
			case "file":
				args = append(args, "--in", "hurl/get_ping.hurl")
			case "stdin":
				args = append(args, "--in", "-")
			}
			run(args...)
			if mode == "gap" {
				for n := 1; n <= quest.MaxTries; n++ {
					if n > 1 {
						run(args...)
					}
					got, err := quest.Load(path)
					if err != nil {
						t.Fatal(err)
					}
					want := quest.TODO
					if n == quest.MaxTries {
						want = quest.REVIEW
					}
					if got.Items[0].State != want {
						t.Fatalf("try %d: got %+v want %v", n, got.Items[0], want)
					}
				}
				return
			}
			run("export")
			s, err = quest.Load(path)
			if err != nil || s.Items[0].State != quest.PASS {
				t.Fatalf("submit: %v %+v", err, s)
			}
			data, err := os.ReadFile(filepath.Join(root, "out.jsonl"))
			if err != nil || strings.Count(string(data), "\n") != 1 {
				t.Fatalf("export: %v %s", err, data)
			}
		})
	}
}
