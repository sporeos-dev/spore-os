package message

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestHasArg(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		arg  string
		want bool
	}{
		{"unquoted", "file.read permission.token=valid ~h", "permission.token", true},
		{"empty value", `file.read permission.token="" ~h`, "permission.token", true},
		{"quoted key", `file.read "permission.token"=valid ~h`, "permission.token", true},
		{"mixed quoted key", `file.read permi"ssion".token=valid ~h`, "permission.token", true},
		{"unicode whitespace", "file.read\tpath=value\u2003~h", "path", true},
		{"response", "~h:file.read path=value ok", "path", true},
		{"publish", "publish file.topic path=value", "path", true},
		{"after multiline value", `file.read body="\npath=hidden\n" path=shown ~h`, "path", true},
		{"bare flag", "file.read permission.token ~h", "permission.token", false},
		{"other argument", "file.read other.permission.token=valid ~h", "permission.token", false},
		{"inside quoted value", `file.read note="permission.token=valid" ~h`, "permission.token", false},
		{"inside nested value", `file.read data=[{key: "permission.token=valid"}] ~h`, "permission.token", false},
		{"inside multiline value", `file.read body="\npermission.token=valid\n" ~h`, "permission.token", false},
		{"command is not an argument", "path=value ~h", "path", false},
		{"different name", "file.read path.extra=value ~h", "path", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasArg(tt.raw, tt.arg); got != tt.want {
				t.Errorf("HasArg(%q, %q) = %t, want %t", tt.raw, tt.arg, got, tt.want)
			}
		})
	}
}

func TestGetArg(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		arg   string
		value string
		found bool
	}{
		{"unquoted", "file.read permission.token=valid ~h", "permission.token", "valid", true},
		{"double quoted", `file.read path="a \"quote\" \\path\nline\rreturn\ttab\q" ~h`, "path", "a \"quote\" \\path\nline\rreturn\ttab\\q", true},
		{"single quoted", `file.read path='a\n"quoted"\path' ~h`, "path", `a\n"quoted"\path`, true},
		{"empty quoted value", `file.read path="" ~h`, "path", "", true},
		{"array", `file.read items=[a, {nested: "x y"}] ~h`, "items", `[a, {nested: "x y"}]`, true},
		{"object", `file.read body={key: "x y"} ~h`, "body", `{key: "x y"}`, true},
		{"multiline", `file.read body="line one\r\nline two\n" ~h`, "body", "line one\r\nline two\n", true},
		{"after multiline value", `file.read body="\npath=hidden\n" path=shown ~h`, "path", "shown", true},
		{"repeated argument", "file.read path=first path=last ~h", "path", "last", true},
		{"quoted key", `file.read "path"=value ~h`, "path", "value", true},
		{"mixed quoted key and value", `file.read pa"th"=a"b c"d ~h`, "path", "ab cd", true},
		{"adjacent quoted sections", `file.read path="one"'two' ~h`, "path", "onetwo", true},
		{"nested quotes preserved", `file.read path=prefix[{"key": "value"}]" end" ~h`, "path", `prefix[{"key": "value"}] end`, true},
		{"unicode whitespace", "file.read\tpath=value\u2003~h", "path", "value", true},
		{"response", "~h:file.read path=value ok", "path", "value", true},
		{"publish", "publish file.topic path=value", "path", "value", true},
		{"absent", "file.read other=value ~h", "path", "", false},
		{"command is not an argument", "path=value ~h", "path", "", false},
		{"different argument", "file.read other.permission.token=valid ~h", "permission.token", "", false},
		{"inside quoted value", `file.read note="permission.token=valid" ~h`, "permission.token", "", false},
		{"inside array", "file.read items=[permission.token=valid] ~h", "permission.token", "", false},
		{"inside multiline value", `file.read body="\npermission.token=valid\n" ~h`, "permission.token", "", false},
		{"bare flag", "file.read permission.token ~h", "permission.token", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, found := GetArg(tt.raw, tt.arg)
			if value != tt.value || found != tt.found {
				t.Errorf("GetArg(%q, %q) = %q, %t; want %q, %t",
					tt.raw, tt.arg, value, found, tt.value, tt.found)
			}
		})
	}
}

func TestGetArgIf(t *testing.T) {
	if got := GetArgIf(`file.read path="" ~h`, "path", "fallback"); got != "" {
		t.Errorf("empty argument = %q, want empty value", got)
	}
	if got := GetArgIf("file.read ~h", "path", "fallback"); got != "fallback" {
		t.Errorf("missing argument = %q, want fallback", got)
	}
}

func TestReplaceArg(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		arg   string
		value string
		want  string
		ok    bool
	}{
		{
			"stream field and literal markers",
			`~h:node.run note="body=<<" data=[{key: "body=<<"}] body=<< body2=<<`,
			"body",
			"hello \"world\"\\path\nline\tend",
			`~h:node.run note="body=<<" data=[{key: "body=<<"}] body="hello \"world\"\\path\nline\tend" body2=<<`,
			true,
		},
		{"empty string", "~h:run output=<<", "output", "", `~h:run output=""`, true},
		{"preserve spacing", "run\tbody=<<\u2003~h", "body", "ok", "run\tbody=\"ok\"\u2003~h", true},
		{"quoted key", `run bo"dy"=<< ~h`, "body", "ok", `run bo"dy"="ok" ~h`, true},
		{"repeated argument", "run body=first body=last ~h", "body", "ok", `run body=first body="ok" ~h`, true},
		{"absent", `run note="body=<<" ~h`, "body", "ok", `run note="body=<<" ~h`, false},
		{"command is not an argument", "body=<< ~h", "body", "ok", "body=<< ~h", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ReplaceArg(tt.raw, tt.arg, tt.value)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("ReplaceArg(%q, %q, %q) = %q, %t; want %q, %t",
					tt.raw, tt.arg, tt.value, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestReplaceArgMalformedMessage(t *testing.T) {
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(previous)

	raw := `~h:run body=<< other="unterminated`
	got, ok := ReplaceArg(raw, "body", "value")
	if got != raw || ok {
		t.Fatalf("ReplaceArg returned %q, %t for malformed message", got, ok)
	}
	if !strings.Contains(log.String(), "malformed message") {
		t.Errorf("missing malformed message log: %q", log.String())
	}
}

func TestRemoveArg(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		arg  string
		want string
		ok   bool
	}{
		{"top-level only", `~h:run note="body=<<" data=[{body: "<<"}] body=<<`, "body", `~h:run note="body=<<" data=[{body: "<<"}] `, true},
		{"quoted key", `run bo"dy"=<< ~h`, "body", `run  ~h`, true},
		{"repeated argument", "run body=one body=two ~h", "body", "run body=one  ~h", true},
		{"absent", `run note="body=<<" ~h`, "body", `run note="body=<<" ~h`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := RemoveArg(tt.raw, tt.arg)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("RemoveArg(%q, %q) = %q, %t; want %q, %t",
					tt.raw, tt.arg, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestRemoveArgMalformedMessage(t *testing.T) {
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(previous)

	raw := `~h:run body=<< other="unterminated`
	got, ok := RemoveArg(raw, "body")
	if got != raw || ok {
		t.Fatalf("RemoveArg returned %q, %t for malformed message", got, ok)
	}
	if !strings.Contains(log.String(), "malformed message") {
		t.Errorf("missing malformed message log: %q", log.String())
	}
}

func TestGetArgMalformedMessage(t *testing.T) {
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(previous)

	value, found := GetArg(`file.read path=value body="unterminated`, "path")
	if found || value != "" {
		t.Errorf("GetArg returned %q, %t for malformed message", value, found)
	}
	if !strings.Contains(log.String(), "malformed message") {
		t.Errorf("missing malformed message log: %q", log.String())
	}
}
