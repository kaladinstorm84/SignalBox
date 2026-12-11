package triggers

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Evaluator evaluates input mapping templates.
type Evaluator struct {
	templatePattern *regexp.Regexp
}

// NewEvaluator creates a new template evaluator.
func NewEvaluator() *Evaluator {
	return &Evaluator{
		templatePattern: regexp.MustCompile(`\{\{\s*([^}]+)\s*\}\}`),
	}
}

// Evaluate processes the input_mapping template with trigger data.
// triggerData contains the trigger output (file path, DB row, etc.)
// pipelineInput contains the user-provided input (for manual triggers)
func (e *Evaluator) Evaluate(
	inputMapping map[string]interface{},
	triggerData map[string]interface{},
	pipelineInput map[string]interface{},
) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	for key, value := range inputMapping {
		evaluated, err := e.evaluateValue(value, triggerData, pipelineInput)
		if err != nil {
			return nil, fmt.Errorf("failed to evaluate input_mapping[%s]: %w", key, err)
		}
		result[key] = evaluated
	}

	return result, nil
}

// evaluateValue recursively evaluates a value (string, number, map, array, etc.)
func (e *Evaluator) evaluateValue(
	value interface{},
	triggerData map[string]interface{},
	pipelineInput map[string]interface{},
) (interface{}, error) {
	switch v := value.(type) {
	case string:
		return e.evaluateString(v, triggerData, pipelineInput)
	case map[string]interface{}:
		result := make(map[string]interface{})
		for k, val := range v {
			evaluated, err := e.evaluateValue(val, triggerData, pipelineInput)
			if err != nil {
				return nil, err
			}
			result[k] = evaluated
		}
		return result, nil
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, val := range v {
			evaluated, err := e.evaluateValue(val, triggerData, pipelineInput)
			if err != nil {
				return nil, err
			}
			result[i] = evaluated
		}
		return result, nil
	default:
		return v, nil
	}
}

// evaluateString processes template expressions in a string.
func (e *Evaluator) evaluateString(
	str string,
	triggerData map[string]interface{},
	pipelineInput map[string]interface{},
) (interface{}, error) {
	// If no templates, return as-is
	if !strings.Contains(str, "{{") {
		return str, nil
	}

	// Check if the entire string is a template expression
	matches := e.templatePattern.FindAllStringSubmatchIndex(str, -1)
	if len(matches) == 1 && matches[0][0] == 0 && matches[0][1] == len(str) {
		// Entire string is a template, evaluate and return the value (not as string)
		expression := e.templatePattern.FindStringSubmatch(str)[1]
		return e.evaluateExpression(expression, triggerData, pipelineInput)
	}

	// Replace templates within the string
	result := e.templatePattern.ReplaceAllStringFunc(str, func(match string) string {
		expression := e.templatePattern.FindStringSubmatch(match)[1]
		value, err := e.evaluateExpression(expression, triggerData, pipelineInput)
		if err != nil {
			return ""
		}
		return fmt.Sprintf("%v", value)
	})

	return result, nil
}

// evaluateExpression evaluates a single template expression.
// Supports:
// - trigger.field_name
// - input.field_name
// - now (current timestamp)
// - uuid (generate UUID)
// - env.VAR_NAME
func (e *Evaluator) evaluateExpression(
	expression string,
	triggerData map[string]interface{},
	pipelineInput map[string]interface{},
) (interface{}, error) {
	expression = strings.TrimSpace(expression)

	// Handle special functions
	if expression == "now" {
		return time.Now().UTC().Format(time.RFC3339), nil
	}

	if expression == "uuid" {
		return generateUUID(), nil
	}

	// Handle variable references: trigger.field, input.field, env.VAR
	parts := strings.SplitN(expression, ".", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid expression: %s", expression)
	}

	prefix := parts[0]
	fieldPath := parts[1]

	var data map[string]interface{}

	switch prefix {
	case "trigger":
		data = triggerData
	case "input":
		data = pipelineInput
	case "env":
		// Not implemented yet, but reserved
		return nil, fmt.Errorf("env variables not yet supported")
	default:
		return nil, fmt.Errorf("unknown variable prefix: %s", prefix)
	}

	return getNestedValue(data, fieldPath), nil
}

// getNestedValue retrieves a value from a nested map using dot notation.
// Example: "user.address.city" with data {"user": {"address": {"city": "NYC"}}}
func getNestedValue(data map[string]interface{}, path string) interface{} {
	parts := strings.Split(path, ".")
	current := interface{}(data)

	for _, part := range parts {
		switch c := current.(type) {
		case map[string]interface{}:
			current = c[part]
		default:
			return nil
		}
	}

	return current
}

// generateUUID creates a simple UUID (not cryptographically secure, for testing).
func generateUUID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
