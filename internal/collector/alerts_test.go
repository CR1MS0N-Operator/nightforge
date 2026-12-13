package collector

import (
	"strings"
	"testing"
)

func TestDefaultThresholdMessagesAreDisplayText(t *testing.T) {
	for _, threshold := range DefaultThresholds {
		if strings.Contains(threshold.Message, "%%") {
			t.Errorf("%s message %q contains a fmt escape instead of display text", threshold.Name, threshold.Message)
		}
	}
}
