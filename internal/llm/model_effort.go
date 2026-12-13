// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package llm

import (
	"fmt"
	"strings"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
)

// ModelEffortDefault is the configuration value that removes a saved effort,
// and the flag value that ignores one for a single run.
const ModelEffortDefault = "default"

// ModelEffortLevels lists every reasoning level OCR understands. A protocol or
// an individual model may support only a subset.
var ModelEffortLevels = []string{"minimal", "low", "medium", "high", "xhigh", "max"}

// ParseModelEffort normalizes one effort value. "" and "default" both mean "no
// override" and return ""; every other value must be a known level.
func ParseModelEffort(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "", ModelEffortDefault:
		return "", nil
	}
	for _, level := range ModelEffortLevels {
		if normalized == level {
			return normalized, nil
		}
	}
	return "", fmt.Errorf("invalid model effort %q: must be one of %s, or default", value, strings.Join(ModelEffortLevels, ", "))
}

// ValidateModelEffortForProtocol rejects levels a wire protocol cannot carry.
// Pi accepts every level here and validates it against the selected model when
// the request is built.
func ValidateModelEffortForProtocol(protocol, level string) error {
	if level == "" {
		return nil
	}
	switch protocol {
	case ProtocolAnthropic, ProtocolAnthropicBedrock:
		if level == "minimal" {
			return fmt.Errorf("model effort %q is not supported by the %s protocol; supported levels: low, medium, high, xhigh, max", level, protocol)
		}
	case ProtocolOpenAIChatCompletions, ProtocolOpenAIResponses, pibridge.Protocol, "":
	default:
		return fmt.Errorf("unknown protocol %q for model effort %q", protocol, level)
	}
	return nil
}
