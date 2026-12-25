package main

import (
	"encoding/json"
	"strings"
)

type GateDecision struct {
	Allowed    bool     `json:"allowed"`
	Reasons    []string `json:"reasons"`
	TestResult string   `json:"test_result"`
}

// classifyTestResult mirrors factory/promotion.py: pass, fail, empty, or forged.
func classifyTestResult(raw any) string {
	if raw == nil {
		return "empty"
	}
	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return "empty"
		}
		return "forged"
	case map[string]any:
		if len(v) == 0 {
			return "empty"
		}
		passedRaw, ok := v["tests_passed"]
		if !ok || passedRaw == nil {
			return "empty"
		}
		passed, ok := passedRaw.(bool)
		if !ok || !passed {
			return "fail"
		}
		exitRaw, ok := v["exit_code"]
		if !ok || exitRaw == nil {
			return "forged"
		}
		// JSON numbers unmarshal as float64 (or json.Number if UseNumber).
		exitZero := false
		switch ec := exitRaw.(type) {
		case float64:
			exitZero = ec == 0
		case int:
			exitZero = ec == 0
		case json.Number:
			n, err := ec.Int64()
			exitZero = err == nil && n == 0
		}
		if !exitZero {
			return "forged"
		}
		outRaw, ok := v["output"]
		if !ok {
			return "forged"
		}
		outStr, ok := outRaw.(string)
		if !ok || strings.TrimSpace(outStr) == "" {
			return "forged"
		}
		return "pass"
	default:
		return "forged"
	}
}

func decidePromotion(computeOK, proofPresent, humanOK bool, testResult any) GateDecision {
	reasons := make([]string, 0)
	if !computeOK {
		reasons = append(reasons, "failed compute check")
	}
	if !proofPresent {
		reasons = append(reasons, "missing proof")
	}
	if !humanOK {
		reasons = append(reasons, "missing human OK")
	}
	status := classifyTestResult(testResult)
	switch status {
	case "empty":
		reasons = append(reasons, "empty test result")
	case "forged":
		reasons = append(reasons, "forged test result")
	case "fail":
		reasons = append(reasons, "failed test result")
	}
	return GateDecision{
		Allowed:    len(reasons) == 0,
		Reasons:    reasons,
		TestResult: status,
	}
}
