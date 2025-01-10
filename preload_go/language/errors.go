package language

import (
	"fmt"
	"strings"
)

type NoLanguageDetectedError struct {
	Language string
}

func (nlde NoLanguageDetectedError) Error() string {
	return "no language detected"
}

type MissingLanguageError struct {
	Language string
}

func (mle MissingLanguageError) Error() string {
	return fmt.Sprintf("%s: no language support found", mle.Language)
}

type SkipLanguageSupportError struct {
	ReasonTag string
	Reason    string
}

func (e SkipLanguageSupportError) Error() string {
	return fmt.Sprintf("skip injection: %s", e.Reason)
}

type LanguageSupportError struct {
	Reason error
}

func (lse LanguageSupportError) Error() string {
	return fmt.Sprintf("error generating language support: %v", lse.Reason)
}

func (lse LanguageSupportError) Unwrap() error {
	return lse.Reason
}

type IgnoreType int

const (
	IgnoreTypeNone IgnoreType = iota
	IgnoreTypeNotInstalled
	IgnoreTypeBuiltin
	IgnoreTypeBuiltinProc
	IgnoreTypeAlreadyInstrumented
	IgnoreTypeNotService
	IgnoreTypeBuiltinArg
	IgnoreTypeLibraryRequirementsHost
	IgnoreTypeLibraryRequirementsDeny
)

func (i IgnoreType) Reason() string {
	return ignoreTypeReason[i]
}

func ToSnakeCase(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "_")
}

type IgnoreError struct {
	Language string
	Type     IgnoreType
	Rule     string
}

var (
	ignoreTypeReason = map[IgnoreType]string{
		IgnoreTypeNone:                    "",
		IgnoreTypeNotInstalled:            "Not installed",
		IgnoreTypeBuiltinArg:              "Argument on builtin ignore list",
		IgnoreTypeBuiltin:                 "Builtin function",
		IgnoreTypeBuiltinProc:             "Builtin function",
		IgnoreTypeAlreadyInstrumented:     "Service is already instrumented",
		IgnoreTypeNotService:              "Not a service",
		IgnoreTypeLibraryRequirementsHost: "Unsupported host architecture combination",
		IgnoreTypeLibraryRequirementsDeny: "Unsupported command env argument",
	}

	ignoreTypeNoTelemetry = map[IgnoreType]bool{
		IgnoreTypeBuiltin:     true,
		IgnoreTypeBuiltinProc: true,
		IgnoreTypeBuiltinArg:  true,
	}
)

func (ie IgnoreError) Error() string {
	ignoreReason := ie.Type.Reason()
	if ignoreReason != "" {
		ignoreReason = ": " + ignoreReason
	}
	return fmt.Sprintf("skipping due to ignore rules for language %s%s", ie.Language, ignoreReason)
}
