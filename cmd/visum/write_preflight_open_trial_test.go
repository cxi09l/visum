package main

import "testing"

func TestOpenSyncsSpaceAccounts(t *testing.T) {
	if !openSyncsSpaceAccounts(false) {
		t.Fatal("a normal database must sync its spaces before an open")
	}
	if openSyncsSpaceAccounts(true) {
		t.Fatal("a demo database must not sync spaces before an open")
	}
}
