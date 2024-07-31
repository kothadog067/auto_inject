package preload_go

import (
	"fmt"
	"strings"

	"go.uber.org/zap"
)

type CommandLineEvaluator struct {
	Logger           *zap.Logger
	Processors       []LangProcessor
	IgnoredArguments IgnoredArguments
}

func UpdateEnvs(oldEnvs []string, newEnvs []string) []string {
	retEnv := make([]string, len(oldEnvs))

	// Keep track of the new envs that were updated in-place so that they aren't added again.
	newEnvsAdded := make(map[string]bool, len(newEnvs))

	for i, oldEnv := range oldEnvs {
		retEnv[i] = oldEnv
		for _, newEnv := range newEnvs {
			newEnvName := strings.Split(newEnv, "=")[0]
			if strings.HasPrefix(oldEnv, newEnvName) {
				retEnv[i] = newEnv
				newEnvsAdded[newEnvName] = true
			}
		}
	}

	// Add the new vars that haven't been seen yet.
	for _, newEnv := range newEnvs {
		if _, ok := newEnvsAdded[strings.Split(newEnv, "=")[0]]; !ok {
			retEnv = append(retEnv, newEnv)
		}
	}
	return retEnv
}

// EnvVar is a key value pair for an environment variable
type EnvVar struct {
	Key   string
	Value string
}

// EnvVarsToString converts a slice of EnvVar structs into a slice of strings in the format "key=value".
func EnvVarsToString(envVars []EnvVar) []string {
	result := make([]string, 0, len(envVars))
	for _, envVar := range envVars {
		result = append(result, fmt.Sprintf("%s=%s", envVar.Key, envVar.Value))
	}
	return result
}
