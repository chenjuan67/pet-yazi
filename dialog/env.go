package dialog

import (
	"os"
	"regexp"
	"strings"
)

var singleEnvVarRe = regexp.MustCompile(`^\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?$`)

// ExpandDefaultEnv expands $VAR or ${VAR} in a parameter default value.
// If the entire default is a single env var reference (e.g. "$PET_YAZI_FILE")
// and that variable is unset, it returns "" so the user gets a clean empty field.
// Otherwise, embedded $VAR references are expanded via os.ExpandEnv.
func ExpandDefaultEnv(defaultVal string) string {
	trimmed := strings.TrimSpace(defaultVal)
	if trimmed == "" {
		return ""
	}
	if m := singleEnvVarRe.FindStringSubmatch(trimmed); len(m) == 2 {
		if val, ok := os.LookupEnv(m[1]); ok {
			return val
		}
		return ""
	}
	if strings.Contains(defaultVal, "$") {
		return os.ExpandEnv(defaultVal)
	}
	return defaultVal
}

// ResolveSpecStatic resolves only static multi-values and $ENV defaults without executing DynamicCmd.
func ResolveSpecStatic(spec ParamSpec) (string, []string) {
	if spec.DynamicCmd != "" {
		return "", nil
	}
	if len(spec.MultiValues) > 0 {
		out := make([]string, len(spec.MultiValues))
		for i, v := range spec.MultiValues {
			out[i] = ExpandDefaultEnv(v)
		}
		return out[0], out
	}
	return ExpandDefaultEnv(spec.DefaultValue), nil
}

// ResolveSpecCandidates resolves a ParamSpec into (defaultValue, candidates),
// handling dynamic $(cmd) expressions, static multi-values, and $ENV expansion.
func ResolveSpecCandidates(spec ParamSpec) (string, []string) {
	if spec.DynamicCmd != "" {
		if resolved, err := ResolveDynamicCandidates(spec.DynamicCmd); err == nil && len(resolved) > 0 {
			return resolved[0], resolved
		}
		return "", nil
	}
	return ResolveSpecStatic(spec)
}
