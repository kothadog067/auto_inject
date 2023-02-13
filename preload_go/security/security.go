package security

import "strings"

func FilterEnvs(envp []string) []string {
	if envp == nil {
		return nil
	}
	out := make([]string, 0, len(envp))
	for _, v := range envp {
		if strings.HasPrefix(v, "DD_") && !strings.HasPrefix(v, "DD_API_KEY") {
			out = append(out, v)
		}
	}
	return out
}
