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

// VarsToString converts a slice of Var structs into a slice of strings in the format "key=value".
func ToString(vars []Var) []string {
	result := make([]string, 0, len(vars))
	for _, v := range vars {
		result = append(result, fmt.Sprintf("%s=%s", v.Key, v.Value))
	}

	return result
}

func MergeEnvVar(current string, toMerge ValMerge) (string, error) {
	if toMerge.MaxLen > 0 && len(current)+len(toMerge.Sep)+len(toMerge.Val) > toMerge.MaxLen {
		return "", fmt.Errorf("env var %s is too long to merge", toMerge.Name)
	}

	// toMerge.Val already exists in the current value
	if mergeIndex := strings.Index(current, toMerge.Val); mergeIndex != -1 {
		// if it's already prefixed with what we need, we don't need to do anything
		if toMerge.Prepend && mergeIndex == 0 {
			return current, nil
		}
		// remove the value to merge from the current value (including the separator before it)
		current = strings.ReplaceAll(current, toMerge.Sep+toMerge.Val, "")
	}

	if toMerge.Prepend {
		return strings.Join([]string{toMerge.Val, current}, toMerge.Sep), nil
	} else {
		return strings.Join([]string{current, toMerge.Val}, toMerge.Sep), nil
	}
}

func Merged(envs []string, toMerge []ValMerge) ([]Var, error) {
	mergedEnvs := make([]Var, 0, len(toMerge))
	for _, v := range toMerge {
		prevVal, ok := GetEnvVar(v.Name, envs)
		if !ok {
			mergedEnvs = append(mergedEnvs, Var{Key: v.Name, Value: v.Val})
			continue
		}
		mergedVal, err := MergeEnvVar(prevVal, v)
		if err != nil {
			return nil, err
		}
		mergedEnvs = append(mergedEnvs, Var{Key: v.Name, Value: mergedVal})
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
