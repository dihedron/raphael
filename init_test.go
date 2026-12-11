package main

import (
	"runtime"
	"testing"
)

func TestEnvPrefix(t *testing.T) {
	cases := map[string]string{
		"/usr/bin/raphael": "RAPHAEL",
		"raphael.exe":      "RAPHAEL",
		"raph-ael":         "RAPH_AEL",
	}
	if runtime.GOOS == "windows" {
		cases[`C:\bin\raphael.exe`] = "RAPHAEL"
	}
	for in, want := range cases {
		if got := envPrefix(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
