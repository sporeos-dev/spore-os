package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	node_event "spored/internal/event/node"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	nodes "spored/internal/nodepool"
	"spored/internal/utilities/file"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

type registryHashEndpoint struct {
	*base.Base
	t        *testing.T
	path     string
	response string
	calls    int
}

func (e *registryHashEndpoint) OnSynchronizedRequest(ctx sync_event.ISynchronizedRequestContext) {
	e.calls++
	req, ok := cparser.ParseAndValidate(ctx.Message())
	if !ok || req.Command != "dev.sporeos.HYPHAE.file.hash" || req.Args["path"] != e.path {
		e.t.Fatalf("unexpected hash request: %q", ctx.Message())
	}
	raw := fmt.Sprintf("~%s:%s %s", req.Handle, req.Command, e.response)
	ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
}

type systemInstallEndpoint struct {
	*base.Base
	binary   string
	checksum string
	messages chan string
}

func (e *systemInstallEndpoint) OnMessage(ctx message_event.IMessageContext) {
	e.messages <- ctx.Message()
}

func (e *systemInstallEndpoint) OnSynchronizedRequest(ctx sync_event.ISynchronizedRequestContext) {
	req, ok := cparser.ParseAndValidate(ctx.Message())
	if !ok {
		return
	}
	var result string
	switch req.Command {
	case "io.confirm":
		result = "ok yes"
	case "dev.sporeos.HYPHAE.file.hash":
		if req.Args["path"] != e.binary {
			return
		}
		result = "ok hash=" + e.checksum
	default:
		return
	}
	raw := fmt.Sprintf("~%s:%s %s", req.Handle, req.Command, result)
	ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
}

func TestSystemInstallRegistersPrivateHyphaeApplication(t *testing.T) {
	event.Init()
	dir := t.TempDir()
	private := filepath.Join(dir, "private")
	if err := os.Mkdir(private, 0700); err != nil {
		t.Fatal(err)
	}
	binary := file.ExecutablePath(filepath.Join(private, "application"))
	if err := os.WriteFile(binary, []byte("application"), 0700); err != nil {
		t.Fatal(err)
	}
	checksum, err := file.CalculateChecksum(binary)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(private, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(private, 0700); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.Stat(binary); !os.IsPermission(err) {
		t.Skip("cannot simulate a path inaccessible to the hub")
	}
	path := filepath.Join(dir, "node.yaml")
	content := "id: example.node\ntrust: system\nnamespace: hyphae\nlaunch: manual\napp: ./private/application\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	pool := nodes.New()
	pool.Open()
	t.Cleanup(pool.Close)
	registry := New()
	registry.path = filepath.Join(dir, "registry.yaml")
	registry.Open()
	t.Cleanup(registry.Close)
	endpoint := &systemInstallEndpoint{Base: base.New(), binary: binary, checksum: checksum, messages: make(chan string, 1)}
	event.Subscribe(endpoint)
	t.Cleanup(func() { event.Unsubscribe(endpoint) })

	command := "dev.sporeos.SPORE.node.install"
	pool.OnRequest(message_event.Request(command+" path="+path+" ~h", "caller", command, "dev.sporeos.SPORE", "h"))
	select {
	case response := <-endpoint.messages:
		if !strings.HasSuffix(response, " ok") {
			t.Fatalf("unexpected install response: %q", response)
		}
	case <-time.After(time.Second):
		t.Fatal("installation did not respond")
	}
	if len(registry.Elements) != 1 || registry.Elements[0].BinaryChecksum != checksum {
		t.Fatalf("unexpected registered executable: %#v", registry.Elements)
	}
}

func TestInstallationHashesPrivateHyphaeApplication(t *testing.T) {
	for _, tt := range []struct {
		name      string
		namespace manifest.Namespace
		response  string
		want      bool
		wantCalls int
	}{
		{"hyphae success", manifest.Hyphae, `ok hash="sha256:test"`, true, 1},
		{"hyphae failure", manifest.Hyphae, `error code=Runtime what="unavailable"`, false, 1},
		{"spore namespace", manifest.Spore, "", false, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			event.Init()
			dir := t.TempDir()
			private := filepath.Join(dir, "private")
			if err := os.Mkdir(private, 0700); err != nil {
				t.Fatal(err)
			}
			binary := file.ExecutablePath(filepath.Join(private, "application"))
			if err := os.WriteFile(binary, []byte("application"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(private, 0000); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(private, 0700); err != nil {
					t.Error(err)
				}
			})
			if _, err := os.Stat(binary); !os.IsPermission(err) {
				t.Skip("cannot simulate a path inaccessible to the hub")
			}

			endpoint := &registryHashEndpoint{Base: base.New(), t: t, path: binary, response: tt.response}
			event.Subscribe(endpoint)
			t.Cleanup(func() { event.Unsubscribe(endpoint) })

			r := New()
			r.path = filepath.Join(dir, "registry.yaml")
			m := manifest.Empty(filepath.Join(dir, "node.yaml"), "sha256:manifest")
			m.ID = "example.node"
			m.Trust = manifest.System
			m.Namespace = tt.namespace
			m.App = "./private/application"
			ctx := node_event.New(m)
			r.OnNodeInstallation(ctx)

			if ctx.Installed() != tt.want || endpoint.calls != tt.wantCalls {
				t.Fatalf("installed=%t, hash calls=%d; want %t, %d", ctx.Installed(), endpoint.calls, tt.want, tt.wantCalls)
			}
			if !tt.want {
				if len(r.Elements) != 0 {
					t.Fatal("failed hash left a registry entry")
				}
				return
			}
			data, err := os.ReadFile(r.path)
			if err != nil {
				t.Fatal(err)
			}
			var saved struct {
				Nodes []struct {
					BinaryChecksum string `yaml:"binaryChecksum"`
				} `yaml:"nodes"`
			}
			if err := yaml.Unmarshal(data, &saved); err != nil {
				t.Fatal(err)
			}
			if len(saved.Nodes) != 1 || saved.Nodes[0].BinaryChecksum != "sha256:test" {
				t.Fatalf("unexpected saved registry: %#v", saved.Nodes)
			}
		})
	}
}

func TestInstallationHashesAccessibleApplicationLocally(t *testing.T) {
	event.Init()
	dir := t.TempDir()
	binary := file.ExecutablePath(filepath.Join(dir, "application"))
	if err := os.WriteFile(binary, []byte("application"), 0700); err != nil {
		t.Fatal(err)
	}
	expected, err := file.CalculateChecksum(binary)
	if err != nil {
		t.Fatal(err)
	}
	r := New()
	r.path = filepath.Join(dir, "registry.yaml")
	m := manifest.Empty(filepath.Join(dir, "node.yaml"), "sha256:manifest")
	m.ID = "example.node"
	m.Trust = manifest.System
	m.Namespace = manifest.Hyphae
	m.App = "./application"
	ctx := node_event.New(m)

	r.OnNodeInstallation(ctx)

	if !ctx.Installed() || len(r.Elements) != 1 || r.Elements[0].BinaryChecksum != expected {
		t.Fatalf("local executable not registered with its checksum: installed=%t elements=%v", ctx.Installed(), r.Elements)
	}
}

func TestInstallationAcknowledgesOnlyAfterRegistrySave(t *testing.T) {
	for _, success := range []bool{true, false} {
		t.Run(map[bool]string{true: "saved", false: "save failed"}[success], func(t *testing.T) {
			event.Init()
			r := New()
			dir := t.TempDir()
			r.path = filepath.Join(dir, "registry.yaml")
			if !success {
				r.path = filepath.Join(dir, "missing", "registry.yaml")
			}
			m := manifest.Empty(filepath.Join(dir, "node.yaml"), "")
			m.ID = "example.node"
			m.Trust = manifest.Developer
			ctx := node_event.New(m)

			r.OnNodeInstallation(ctx)

			if ctx.Installed() != success {
				t.Fatalf("Installed() = %t, want %t", ctx.Installed(), success)
			}
			if success {
				if len(r.Elements) != 1 {
					t.Fatalf("registry elements = %d, want 1", len(r.Elements))
				}
				if _, err := os.Stat(r.path); err != nil {
					t.Fatalf("registry was not saved: %v", err)
				}
			} else if len(r.Elements) != 0 {
				t.Fatalf("failed installation left %d registry elements", len(r.Elements))
			}
		})
	}
}
