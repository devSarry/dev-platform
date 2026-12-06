package alerts

import (
	"strconv"
	"strings"

	"app/models"
)

// Condition describes a rule in the portal's plain words.
func Condition(rule models.AlertRule) string {
	threshold := strconv.FormatFloat(rule.Threshold, 'f', -1, 64)

	switch rule.Key {
	case models.AlertCrashLoop:
		return "Container restarts above " + threshold + " in " + rule.ForDuration + ", or CrashLoopBackOff"
	case models.AlertErrorRate:
		return "5xx rate above " + threshold + "% for " + rule.ForDuration
	case models.AlertLatency:
		return "p95 latency above " + threshold + "s for " + rule.ForDuration
	case models.AlertMemory:
		return "Memory above " + threshold + "% of the limit for " + rule.ForDuration
	case models.AlertCPU:
		return "CPU above " + threshold + "% of the limit for " + rule.ForDuration
	case models.AlertCustom:
		if rule.Expr != nil {
			return *rule.Expr
		}
	}

	return strings.TrimSpace(rule.Name)
}
