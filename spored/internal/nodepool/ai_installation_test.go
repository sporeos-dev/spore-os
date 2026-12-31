package nodes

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
	"testing"
)

type installationHandler struct {
	*base.Base
	acknowledge bool
	calls       int
}

func (h *installationHandler) OnNodeInstallation(ctx node_event.INodeInstallationContext) {
	h.calls++
	if h.acknowledge {
		ctx.SetInstalled()
	}
}

func TestNodeInstallValidatesAndRequiresRegistryAcknowledgment(t *testing.T) {
	tests := []struct {
		name        string
		extra       string
		acknowledge bool
		want        bool
		wantCalls   int
	}{
		{"registered", "", true, true, 1},
		{"registry failure", "", false, false, 1},
		{"reserved name", "api:\n  - name: call\n    inputs:\n      - name: cast\n", true, false, 0},
		{"invalid namespace", "namespace: any\n", true, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event.Init()
			handler := &installationHandler{Base: base.New(), acknowledge: tt.acknowledge}
			event.Subscribe(handler)
			t.Cleanup(func() { event.Unsubscribe(handler) })

			path := filepath.Join(t.TempDir(), "node.yaml")
			content := "id: example.node\ntrust: standard\napp: binary.exe\n" + tt.extra
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(filepath.Dir(path), "binary.exe"), nil, 0700); err != nil {
				t.Fatal(err)
			}

			if got := New().nodeInstall(path, "example.caller"); got != tt.want || handler.calls != tt.wantCalls {
				t.Fatalf("nodeInstall() = %t, handler calls = %d; want %t, %d", got, handler.calls, tt.want, tt.wantCalls)
			}
		})
	}
}

func TestNodeInstallRejectsMissingLazyDeveloperApplication(t *testing.T) {
	event.Init()
	registry := &installationHandler{Base: base.New(), acknowledge: true}
	confirm := &lifecycleHyphae{
		Base: base.New(),
		handle: func(sync_event.ISynchronizedRequestContext) {
			t.Error("missing application did not stop install before prompting")
		},
	}
	event.Subscribe(registry)
	event.Subscribe(confirm)
	t.Cleanup(func() {
		event.Unsubscribe(confirm)
		event.Unsubscribe(registry)
	})

	path := filepath.Join(t.TempDir(), "node.yaml")
	content := "id: example.node\ntrust: developer\nnamespace: hyphae\nlaunch: lazy\napp: ./missing application.exe\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	if New().nodeInstall(path, "example.caller") || registry.calls != 0 {
		t.Fatal("install did not reject the missing application before registration")
	}
}

func TestInstallApplicationCheckUsesHyphaeForPrivatePath(t *testing.T) {
	dir := t.TempDir()
	privateDir := filepath.Join(dir, "private")
	if err := os.Mkdir(privateDir, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(privateDir, 0700); err != nil {
			t.Error(err)
		}
	})
	path := filepath.Join(dir, "node.yaml")
	binary := filepath.Join(privateDir, "application.exe")
	if _, err := os.Stat(binary); !os.IsPermission(err) {
		t.Skip("cannot simulate a path inaccessible to the hub")
	}
	content := "id: example.node\ntrust: standard\nnamespace: hyphae\napp: ./private/application.exe\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name, response string
		want           bool
	}{
		{"present", `ok hash="sha256:test"`, true},
		{"missing", `error code=Runtime what="no such file or directory"`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			event.Init()
			registry := &installationHandler{Base: base.New(), acknowledge: true}
			handler := &lifecycleHyphae{
				Base: base.New(),
				handle: func(ctx sync_event.ISynchronizedRequestContext) {
					req, ok := cparser.ParseAndValidate(ctx.Message())
					if !ok || req.Command != "dev.sporeos.HYPHAE.file.hash" || req.Args["path"] != binary {
						t.Fatalf("unexpected Hyphae request: %q", ctx.Message())
					}
					raw := fmt.Sprintf("~%s:%s %s", req.Handle, req.Command, tt.response)
					ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
				},
			}
			event.Subscribe(registry)
			event.Subscribe(handler)
			t.Cleanup(func() {
				event.Unsubscribe(handler)
				event.Unsubscribe(registry)
			})

			if got := New().nodeInstall(path, "example.caller"); got != tt.want || (registry.calls != 0) != tt.want {
				t.Fatalf("nodeInstall() = %t, registry calls = %d; want success = %t", got, registry.calls, tt.want)
			}
		})
	}
}
