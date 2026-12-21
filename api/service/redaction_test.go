// SPDX-License-Identifier: Apache-2.0
package service

import (
	"strings"
	"testing"

	"github.com/kikudesuyo/error-agent/api/entity"
)

func TestRedactText(t *testing.T) {
	for _, input := range []string{
		`{"password":"hunter2xyz"}`,
		`{"api_key": "hunter2xyz"}`,
		`token='hunter2xyz'`,
		`password=hunter2xyz, next=1`,
		`Authorization: Basic hunter2xyz`,
		`{"authorization":"Bearer hunter2xyz"}`,
		`dial postgres://app:hunter2xyz@db:5432/x failed`,
		`Cookie: sid=hunter2xyz`,
	} {
		if got := redactText(input); strings.Contains(got, "hunter2xyz") {
			t.Errorf("%q -> %q", input, got)
		}
	}
	if got := redactText("record not found"); got != "record not found" {
		t.Errorf("plain text changed: %q", got)
	}
}

func TestRedactedFieldsFitColumns(t *testing.T) {
	event := redactEvent(entity.PostErrorEventRequest{ErrorType: strings.Repeat("a@b.co ", 18)})
	if len([]rune(event.ErrorType)) > 128 {
		t.Fatalf("error type length = %d", len(event.ErrorType))
	}
}
