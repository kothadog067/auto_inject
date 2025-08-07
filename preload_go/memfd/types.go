package memfd

// MemfdInfo is the structure that holds the metadata for the injector. It is passed to the target process via a memfd.
type MemfdInfo struct {
	// RuntimeID is a unique identifier for the runtime. It is used to identify the injector and the target process.
	RuntimeID string `json:"runtime_id"`
	// LanguageName is the name of the language dectected by the injector.
	LanguageName string `json:"language_name"`
	// LanguageVersion is the version of the language determined by the injector.
	LanguageVersion string `json:"language_version"`
}
