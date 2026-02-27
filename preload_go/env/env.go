package env

import (
	"fmt"
	"strings"
)

// Var is a key value pair for an environment variable
type Var struct {
	Key   string
	Value string
}

type MergeStrategy struct {
	MaxLen  int    // Maximum length of the merged value
	Sep     string // Separator to use when merging values
	Prepend bool   // If true, the new value will be prepended to the existing
}

// VarsToString converts a slice of Var structs into a slice of strings in the format "key=value".
func ToString(vars []Var) []string {
	result := make([]string, 0, len(vars))
	for _, v := range vars {
		result = append(result, fmt.Sprintf("%s=%s", v.Key, v.Value))
	}

	return result
}

// MergeEnvVar merges a value into an existing environment variable value.
// The merging behavior is controlled by the ValMerge struct:
// - If Prepend is true, the value will be prepended to currentVal (<Value>[Sep]<currentVal.Value>)
// - If Prepend is false, the value will be appended to currentVal value (or left unchanged if it already exists) (<currentVal.Value>[Sep]<Value>)
func MergeEnvVar(currentVal Var, valueToMerge Var, strategy MergeStrategy) (Var, error) {
	// LD_PRELOAD special case when prepending:
	// keep *launcher.preload.so* first, then the new value, then the rest.
	if strategy.Prepend && currentVal.Key == "LD_PRELOAD" && strings.Contains(currentVal.Value, "/launcher.preload.so") {
		parts := strings.Split(currentVal.Value, strategy.Sep)
		var launcher string
		rest := make([]string, 0, len(parts))

		for _, p := range parts {
			if p == "" {
				continue
			}
			if strings.Contains(p, "/launcher.preload.so") && launcher == "" {
				launcher = p
				continue
			}
			// remove existing occurrences of the value to merge
			if p == valueToMerge.Value {
				continue
			}
			rest = append(rest, p)
		}

		if launcher != "" {
			newParts := []string{launcher}

			// don't duplicate the launcher token
			if valueToMerge.Value != "" && valueToMerge.Value != launcher {
				newParts = append(newParts, valueToMerge.Value)
			}

			newParts = append(newParts, rest...)
			merged := strings.Join(newParts, strategy.Sep)

			if strategy.MaxLen > 0 && len(merged) > strategy.MaxLen {
				return Var{}, fmt.Errorf("env var %s is too long to merge", currentVal.Key)
			}

			return Var{Key: currentVal.Key, Value: merged}, nil
		}
	}
	// check if currentVal.Value already contains the value to merge
	if mergeIndex := strings.Index(currentVal.Value, valueToMerge.Value); mergeIndex != -1 {
		// if it's already prefixed with what we need, we don't need to do anything
		if strategy.Prepend && mergeIndex == 0 {
			return currentVal, nil
		}
		// remove the value to merge from the currentVal value (including the separator before it)
		currentVal.Value = strings.ReplaceAll(currentVal.Value, strategy.Sep+valueToMerge.Value, "")
	} else if strategy.MaxLen > 0 && len(currentVal.Value)+len(strategy.Sep)+len(valueToMerge.Value) > strategy.MaxLen {
		//if not check if there is enough room to add the new value
		return Var{}, fmt.Errorf("env var %s is too long to merge", currentVal.Key)
	}

	if strategy.Prepend {
		return Var{Key: currentVal.Key, Value: strings.Join([]string{valueToMerge.Value, currentVal.Value}, strategy.Sep)}, nil
	}

	return Var{Key: currentVal.Key, Value: strings.Join([]string{currentVal.Value, valueToMerge.Value}, strategy.Sep)}, nil
}

func Merged(envs []string, toMerge []ValMerge) ([]Var, error) {
	mergedEnvs := make([]Var, 0, len(toMerge))
	for _, v := range toMerge {
		prevVal, ok := GetEnvVar(v.Name, envs)
		if !ok {
			mergedEnvs = append(mergedEnvs, Var{Key: v.Name, Value: v.Val})
			continue
		}
		mergedVal, err := MergeEnvVar(Var{Key: v.Name, Value: prevVal}, Var{Key: v.Name, Value: v.Val}, MergeStrategy{
			MaxLen:  v.MaxLen,
			Sep:     v.Sep,
			Prepend: v.Prepend,
		})
		if err != nil {
			return nil, err
		}
		mergedEnvs = append(mergedEnvs, mergedVal)
	}

	return mergedEnvs, nil
}

type ValMerge struct {
	Name, Val, Sep string
	Prepend        bool
	MaxLen         int
}

func GetEnvVar(key string, envs []string) (string, bool) {
	for _, v := range envs {
		if strings.HasPrefix(v, key+"=") {
			return strings.TrimPrefix(v, key+"="), true
		}
	}

	return "", false
}
