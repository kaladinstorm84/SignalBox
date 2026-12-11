package triggers

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// ConditionEvaluator evaluates trigger conditions against trigger data.
type ConditionEvaluator struct {
}

// NewConditionEvaluator creates a new condition evaluator.
func NewConditionEvaluator() *ConditionEvaluator {
	return &ConditionEvaluator{}
}

// Evaluate evaluates a condition against trigger data.
// Supports simple comparisons like:
//   - "count > 0"
//   - "status == 'active'"
//   - "length > 10"
//   - "value >= 5"
//   - "name != 'test'"
func (ce *ConditionEvaluator) Evaluate(condition string, data map[string]interface{}) (bool, error) {
	condition = strings.TrimSpace(condition)
	if condition == "" {
		return true, nil // Empty condition always passes
	}

	// Parse the condition: "field op value"
	parts := ce.parseCondition(condition)
	if len(parts) < 3 {
		return false, fmt.Errorf("invalid condition format: %s (expected 'field op value')", condition)
	}

	fieldName := strings.TrimSpace(parts[0])
	operator := strings.TrimSpace(parts[1])
	expectedValue := strings.TrimSpace(strings.Join(parts[2:], " "))

	// Get field value from data
	fieldValue, exists := data[fieldName]
	if !exists {
		// Field doesn't exist - return false for most operators, true for !=
		return operator == "!=" || operator == "not", nil
	}

	return ce.compare(fieldValue, operator, expectedValue)
}

// parseCondition splits condition into [field, operator, value]
func (ce *ConditionEvaluator) parseCondition(condition string) []string {
	operators := []string{"==", "!=", "<=", ">=", "<", ">"}

	for _, op := range operators {
		if strings.Contains(condition, op) {
			parts := strings.SplitN(condition, op, 2)
			if len(parts) == 2 {
				return []string{parts[0], op, parts[1]}
			}
		}
	}

	return nil
}

// compare compares a value against an expected value using an operator
func (ce *ConditionEvaluator) compare(fieldValue interface{}, operator string, expectedValue string) (bool, error) {
	expectedValue = strings.TrimSpace(expectedValue)

	switch operator {
	case "==":
		return ce.equals(fieldValue, expectedValue)
	case "!=":
		eq, err := ce.equals(fieldValue, expectedValue)
		return !eq, err
	case ">":
		return ce.greaterThan(fieldValue, expectedValue)
	case ">=":
		return ce.greaterOrEqual(fieldValue, expectedValue)
	case "<":
		return ce.lessThan(fieldValue, expectedValue)
	case "<=":
		return ce.lessOrEqual(fieldValue, expectedValue)
	default:
		return false, fmt.Errorf("unknown operator: %s", operator)
	}
}

// equals checks if a value equals an expected value
func (ce *ConditionEvaluator) equals(value interface{}, expected string) (bool, error) {
	// Handle quoted strings
	if (strings.HasPrefix(expected, "'") && strings.HasSuffix(expected, "'")) ||
		(strings.HasPrefix(expected, "\"") && strings.HasSuffix(expected, "\"")) {
		expected = expected[1 : len(expected)-1]
		return fmt.Sprintf("%v", value) == expected, nil
	}

	// Handle booleans
	if strings.ToLower(expected) == "true" {
		if b, ok := value.(bool); ok {
			return b, nil
		}
		return strings.ToLower(fmt.Sprintf("%v", value)) == "true", nil
	}
	if strings.ToLower(expected) == "false" {
		if b, ok := value.(bool); ok {
			return !b, nil
		}
		return strings.ToLower(fmt.Sprintf("%v", value)) == "false", nil
	}

	// Try numeric comparison
	v := ce.toFloat(value)
	exp := ce.toFloat(expected)
	if v != nil && exp != nil {
		return *v == *exp, nil
	}

	// String comparison
	return fmt.Sprintf("%v", value) == expected, nil
}

// greaterThan checks if a value is greater than expected
func (ce *ConditionEvaluator) greaterThan(value interface{}, expected string) (bool, error) {
	v := ce.toFloat(value)
	exp := ce.toFloat(expected)
	if v == nil || exp == nil {
		return false, fmt.Errorf("cannot compare non-numeric values with >")
	}
	return *v > *exp, nil
}

// greaterOrEqual checks if a value is greater than or equal to expected
func (ce *ConditionEvaluator) greaterOrEqual(value interface{}, expected string) (bool, error) {
	v := ce.toFloat(value)
	exp := ce.toFloat(expected)
	if v == nil || exp == nil {
		return false, fmt.Errorf("cannot compare non-numeric values with >=")
	}
	return *v >= *exp, nil
}

// lessThan checks if a value is less than expected
func (ce *ConditionEvaluator) lessThan(value interface{}, expected string) (bool, error) {
	v := ce.toFloat(value)
	exp := ce.toFloat(expected)
	if v == nil || exp == nil {
		return false, fmt.Errorf("cannot compare non-numeric values with <")
	}
	return *v < *exp, nil
}

// lessOrEqual checks if a value is less than or equal to expected
func (ce *ConditionEvaluator) lessOrEqual(value interface{}, expected string) (bool, error) {
	v := ce.toFloat(value)
	exp := ce.toFloat(expected)
	if v == nil || exp == nil {
		return false, fmt.Errorf("cannot compare non-numeric values with <=")
	}
	return *v <= *exp, nil
}

// toFloat converts a value to float64, or nil if not convertible
func (ce *ConditionEvaluator) toFloat(value interface{}) *float64 {
	switch v := value.(type) {
	case float64:
		return &v
	case float32:
		f := float64(v)
		return &f
	case int:
		f := float64(v)
		return &f
	case int64:
		f := float64(v)
		return &f
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return &f
		}
	}

	// Try reflection for numeric types
	val := reflect.ValueOf(value)
	switch val.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		f := float64(val.Int())
		return &f
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		f := float64(val.Uint())
		return &f
	case reflect.Float32, reflect.Float64:
		f := val.Float()
		return &f
	}

	return nil
}
