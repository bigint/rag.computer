package chat

import (
	"slices"
)

func metadataMatches(metadata map[string]any, filters map[string]any) bool {
	for field, value := range filters {
		actual := metadata[field]
		operators, isObject := value.(map[string]any)
		if !isObject {
			if !isFilterScalar(value) || !sameValue(actual, value) {
				return false
			}
			continue
		}
		if len(operators) == 0 {
			return false
		}
		for op, operand := range operators {
			if !operatorMatches(actual, op, operand) {
				return false
			}
		}
	}
	return true
}

func operatorMatches(actual any, op string, operand any) bool {
	switch op {
	case "$eq":
		return isFilterScalar(operand) && sameValue(actual, operand)
	case "$ne":
		return isFilterScalar(operand) && !sameValue(actual, operand)
	case "$in":
		list, ok := operand.([]any)
		if !ok {
			return false
		}
		return slices.ContainsFunc(list, func(item any) bool { return sameValue(actual, item) })
	case "$gt", "$gte", "$lt", "$lte":
		target, ok := operand.(float64)
		if !ok {
			return false
		}
		value, ok := orderedNumber(actual)
		if !ok {
			return false
		}
		switch op {
		case "$gt":
			return value > target
		case "$gte":
			return value >= target
		case "$lt":
			return value < target
		}
		return value <= target
	}
	return false
}

func isFilterScalar(v any) bool {
	switch v.(type) {
	case string, bool, float64:
		return true
	}
	return false
}

func orderedNumber(v any) (float64, bool) {
	switch value := v.(type) {
	case float64:
		return value, true
	case bool:
		if value {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func sameValue(a, b any) bool {
	switch left := a.(type) {
	case float64:
		switch right := b.(type) {
		case float64:
			return left == right
		case bool:
			return right && left == 1 || !right && left == 0
		}
	case bool:
		switch right := b.(type) {
		case bool:
			return left == right
		case float64:
			return left && right == 1 || !left && right == 0
		}
	case string:
		right, ok := b.(string)
		return ok && left == right
	}
	return false
}
