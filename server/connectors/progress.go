package connectors

import (
	"math"
)

const maxErrors = 50

type counters struct {
	found   int
	created int
	updated int
	skipped int
	deleted int
	failed  int
	errors  []map[string]any
}

func (c *counters) fail(remoteID, name, message string) {
	c.failed++
	if len(c.errors) < maxErrors {
		c.errors = append(c.errors, map[string]any{"remote_id": remoteID, "name": name, "error": message})
	}
}

func (c *counters) processed() int {
	return c.created + c.updated + c.skipped + c.failed
}

func (c *counters) counts() map[string]any {
	return map[string]any{
		"created": c.created,
		"updated": c.updated,
		"skipped": c.skipped,
		"deleted": c.deleted,
		"failed":  c.failed,
	}
}

func (c *counters) errorList() []map[string]any {
	if c.errors == nil {
		return []map[string]any{}
	}
	return c.errors
}

var fixedPercent = map[string]int{
	"queued":         0,
	"authenticating": 5,
	"scanning":       12,
	"finalizing":     98,
	"complete":       100,
	"failed":         100,
}

var percentRanges = map[string][2]int{
	"syncing":  {15, 85},
	"removing": {85, 95},
}

func progressPercent(phase string, processed, total int) int {
	if percent, ok := fixedPercent[phase]; ok {
		return percent
	}
	span := percentRanges[phase]
	if total <= 0 {
		return span[0]
	}
	ratio := min(1, max(0, float64(processed)/float64(total)))
	return int(math.RoundToEven(float64(span[0]) + float64(span[1]-span[0])*ratio))
}

func progressDetails(phase, message string, c counters, processed, total int) map[string]any {
	return map[string]any{
		"phase":             phase,
		"message":           message,
		"current_item_id":   nil,
		"current_item_name": nil,
		"progress_percent":  progressPercent(phase, processed, total),
		"processed_items":   processed,
		"total_items":       total,
		"counts":            c.counts(),
	}
}
