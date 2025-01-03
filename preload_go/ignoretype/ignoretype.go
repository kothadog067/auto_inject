package ignoretype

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

func (i IgnoreType) Reason() string {
	return ignoreTypeReason[i]
}

func (i IgnoreType) NoTelemetry() bool {
	return ignoreTypeNoTelemetry[i]
}
