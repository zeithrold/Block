package main

import (
	"strings"
	"testing"

	"github.com/zeithrold/block/internal/accounts"
)

func TestAccountTableSeparatesProviderFromPlayer(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("FORCE_COLOR", "")
	const accountID = "authlib:test-provider:test-account"
	var out strings.Builder
	state := accounts.State{
		Accounts:  []accounts.Account{{ID: accountID, Name: "Steve", Provider: "authlib", Server: "https://skin.example.net/yggdrasil/"}},
		DefaultID: accountID,
	}
	if err := printAccountTable(&out, state); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 || strings.Join(strings.Fields(lines[0]), " ") != "PLAYER SOURCE PROVIDER DEFAULT" ||
		strings.Join(strings.Fields(lines[1]), " ") != "Steve Authlib https://skin.example.net/yggdrasil/ Yes" {
		t.Fatalf("unexpected account table: %q", out.String())
	}
}

func TestTableOutputKeepsUntrustedFieldsOnTheirRow(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("FORCE_COLOR", "")
	var out strings.Builder
	err := printTable(&out, []string{"PROJECT ID", "PROJECT", "SLUG"}, [][]string{
		{"42", "方塊\n工具\x07", "block-tools"},
		{"1024", "Sodium", "sodium"},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 || strings.Join(strings.Fields(lines[0]), " ") != "PROJECT ID PROJECT SLUG" {
		t.Fatalf("unexpected table layout: %q", out.String())
	}
	if !strings.Contains(lines[1], "方塊 工具") || !strings.Contains(lines[1], "block-tools") || strings.ContainsRune(lines[1], '\x07') {
		t.Fatalf("unexpected project row: %q", lines[1])
	}
}
