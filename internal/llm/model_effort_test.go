// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package llm

import (
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
)

func TestParseModelEffort(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"  ", ""},
		{"default", ""},
		{" Default ", ""},
		{"minimal", "minimal"},
		{"LOW", "low"},
		{" high ", "high"},
		{"xhigh", "xhigh"},
		{"max", "max"},
	}
	for _, tc := range cases {
		got, err := ParseModelEffort(tc.in)
		if err != nil {
			t.Errorf("ParseModelEffort(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseModelEffort(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, invalid := range []string{"none", "medium2", "off"} {
		if _, err := ParseModelEffort(invalid); err == nil || !strings.Contains(err.Error(), "invalid model effort") {
			t.Errorf("ParseModelEffort(%q) error = %v", invalid, err)
		}
	}
}

func TestValidateModelEffortForProtocol(t *testing.T) {
	for _, protocol := range []string{ProtocolOpenAIChatCompletions, ProtocolOpenAIResponses, pibridge.Protocol, ""} {
		for _, level := range ModelEffortLevels {
			if err := ValidateModelEffortForProtocol(protocol, level); err != nil {
				t.Errorf("%s/%s rejected: %v", protocol, level, err)
			}
		}
	}
	for _, protocol := range []string{ProtocolAnthropic, ProtocolAnthropicBedrock} {
		if err := ValidateModelEffortForProtocol(protocol, "minimal"); err == nil || !strings.Contains(err.Error(), "not supported") {
			t.Errorf("%s accepted minimal: %v", protocol, err)
		}
		for _, level := range []string{"low", "medium", "high", "xhigh", "max"} {
			if err := ValidateModelEffortForProtocol(protocol, level); err != nil {
				t.Errorf("%s/%s rejected: %v", protocol, level, err)
			}
		}
	}
}
