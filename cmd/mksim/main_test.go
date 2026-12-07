package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"mksim/internal/cli"
)

func TestRunHelloWorldPOAndRIM(t *testing.T) {
	dir := t.TempDir()
	tape := filepath.Join(dir, "test.tape")

	for _, file := range []string{
		"../../examples/hello_world/hello.po",
		"../../examples/hello_world/hello.rim",
	} {
		var stdout, stderr bytes.Buffer
		code := run(cli.Args{
			InFile:    file,
			NoGui:     true,
			EXIT:      true,
			Return:    true,
			ITapeFile: tape,
			OTapeFile: tape,
		}, strings.NewReader(""), &stdout, &stderr)

		if code != 0 {
			t.Fatalf("run(%s) exit code = %d, want 0 (stderr=%q)", file, code, stderr.String())
		}
		want := "Hello, world!\n0\n"
		if stdout.String() != want {
			t.Fatalf("run(%s) stdout = %q, want %q", file, stdout.String(), want)
		}
	}
}

func TestRunTeletypeEcho(t *testing.T) {
	dir := t.TempDir()
	tape := filepath.Join(dir, "test.tape")

	var stdout, stderr bytes.Buffer
	code := run(cli.Args{
		InFile:    "../../examples/teletype_echo/echo.po",
		NoGui:     true,
		EXIT:      true,
		ITapeFile: tape,
		OTapeFile: tape,
	}, strings.NewReader("hi\n"), &stdout, &stderr)

	if code != 0 {
		t.Fatalf("echo.po exit code = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	if stdout.String() != "hi\n" {
		t.Fatalf("echo.po stdout = %q, want %q", stdout.String(), "hi\n")
	}
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	tape := filepath.Join(dir, "test.tape")

	var stdout, stderr bytes.Buffer
	code := run(cli.Args{
		InFile:    filepath.Join(dir, "nonexistent.po"),
		NoGui:     true,
		EXIT:      true,
		ITapeFile: tape,
		OTapeFile: tape,
	}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("missing program exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "error loading program") {
		t.Fatalf("expected program load error on stderr, got %q", stderr.String())
	}

	stderr.Reset()
	code = run(cli.Args{
		InFile:    "../../examples/hello_world/hello.po",
		NoGui:     true,
		EXIT:      true,
		ITapeFile: filepath.Join(dir, "missing-dir", "in.tape"),
		OTapeFile: tape,
	}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("bad input tape exit code = %d, want 1", code)
	}
}
