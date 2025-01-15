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

func MergeEnvVar(key, valA, valB string, sep string, maxlen int, prepend bool) (string, error) {
	if maxlen > 0 && len(valA)+len(sep)+len(valB) > maxlen {
		return "", fmt.Errorf("env var %s is too long to merge", key)
	}
	if prepend {
		return strings.Join([]string{valB, valA}, sep), nil
	}
	return strings.Join([]string{valA, valB}, sep), nil
}

func Merged(envs []string, toMerge []ValMerge) ([]Var, error) {
	mergedEnvs := make([]Var, 0, len(toMerge))
	for _, v := range toMerge {
		prevVal, ok := GetEnvVar(v.Name, envs)
		if !ok {
			mergedEnvs = append(mergedEnvs, Var{Key: v.Name, Value: v.Val})
			continue
		}
		mergedVal, err := MergeEnvVar(v.Name, prevVal, v.Val, v.Sep, v.MaxLen, v.Prepend)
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
