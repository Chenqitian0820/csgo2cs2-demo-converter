package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	input := filepath.Join(dir, "源录像.dem")
	header := make([]byte, 1072)
	copy(header, []byte("HL2DEMO\x00"))
	header[8] = 4
	copy(header[536:], []byte("de_dust2"))
	if e := os.WriteFile(input, header, 0600); e != nil {
		t.Fatal(e)
	}
	donor := filepath.Join(dir, "模板.dem")
	if e := os.WriteFile(donor, []byte("PBDEMS2\x00"), 0600); e != nil {
		t.Fatal(e)
	}
	return input, donor
}
func TestReadSourceAndConvertArgs(t *testing.T) {
	input, donor := fixture(t)
	s, e := readSource(input)
	if e != nil || s["map"] != "de_dust2" || s["output"] != strings.TrimSuffix(input, ".dem")+"-cs2.dem" {
		t.Fatal(s, e)
	}
	q := request{Input: input, Donor: donor, Output: s["output"], Inspect: "off", Verify: true}
	v, overwrite, e := validateConvert(q)
	if e != nil || overwrite {
		t.Fatal(v, e)
	}
	want := []string{"convert", "-i", input, "-o", v.Output, "-map", "de_dust2", "-d", donor, "--verify", "-synthetic-inspect", "off"}
	if !reflect.DeepEqual(convertArgs(v), want) {
		t.Fatal(convertArgs(v))
	}
	for _, path := range []string{input, donor} {
		q.Output = path
		if _, _, e = validateConvert(q); e == nil {
			t.Fatal("unsafe overwrite")
		}
	}
	q.Output = s["output"]
	if e = os.WriteFile(q.Output, []byte("old output"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, overwrite, e = validateConvert(q); !overwrite || e == nil {
		t.Fatal("missing confirmation")
	}
	q.Force = true
	if _, overwrite, e = validateConvert(q); overwrite || e != nil {
		t.Fatal("confirmed overwrite rejected", e)
	}
	q.Donor = input
	if _, _, e = validateConvert(q); e == nil {
		t.Fatal("invalid donor accepted")
	}
}
func TestLoopbackSecurity(t *testing.T) {
	input, _ := fixture(t)
	a := &app{host: "127.0.0.1:34567", token: "testkey", s: viewState{Phase: "idle"}}
	req := func(method, path, host, origin string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(request{Path: input})
		r := httptest.NewRequest(method, "http://"+host+path, bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		a.handle(w, r)
		return w
	}
	if w := req("POST", "/testkey/api/source", a.host, "http://"+a.host); w.Code != 200 || !strings.Contains(w.Body.String(), "de_dust2") {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, test := range []struct {
		path, host, origin string
		code               int
	}{
		{"/wrong/api/source", a.host, "http://" + a.host, 404},
		{"/testkey/api/source", "example.com", "http://" + a.host, 404},
		{"/testkey/api/source", a.host, "https://example.com", 403},
		{"/testkey/api/source", a.host, "", 403},
	} {
		if w := req("POST", test.path, test.host, test.origin); w.Code != test.code {
			t.Fatalf("request %+v got %d", test, w.Code)
		}
	}
	if w := req(http.MethodGet, "/testkey/", a.host, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Demo Converter") {
		t.Fatal(w.Code)
	}
}
func TestProcessLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	input, donor := fixture(t)
	cli := filepath.Join(filepath.Dir(input), "cli")
	// This executable is only a test stand-in. Actual CLI/engine are unchanged.
	script := "#!/bin/sh\nif [ \"$1\" = find-donor ]; then printf '%s\\n' '{\"found\":true,\"path\":\"" + donor + "\"}'; exit 0; fi\necho start\ncase \"$5\" in *cancel*) sleep 30 ;; esac\necho finished\n"
	if e := os.WriteFile(cli, []byte(script), 0700); e != nil {
		t.Fatal(e)
	}
	a := &app{dir: filepath.Dir(input), cli: cli, s: viewState{Phase: "idle"}}
	wait := func() {
		t.Helper()
		for i := 0; i < 300; i++ {
			if !a.snapshot().Busy {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("task stuck")
	}
	if e := a.startFind(input); e != nil {
		t.Fatal(e)
	}
	wait()
	if s := a.snapshot(); s.Phase != "success" || s.Donor != donor {
		t.Fatal(s)
	}
	q := request{Input: input, Donor: donor, Output: filepath.Join(filepath.Dir(input), "actual.dem"), Map: "de_dust2", Inspect: "off", Verify: true}
	if e := a.startConvert(q); e != nil {
		t.Fatal(e)
	}
	wait()
	if s := a.snapshot(); s.Phase != "success" || !strings.Contains(s.Log, "finished") {
		t.Fatal(s)
	}
	q.Output = filepath.Join(filepath.Dir(input), "cancel.dem")
	if e := a.startConvert(q); e != nil {
		t.Fatal(e)
	}
	if e := a.cancel(); e != nil {
		t.Fatal(e)
	}
	wait()
	if s := a.snapshot(); s.Phase != "cancelled" {
		t.Fatal(s)
	}
}
