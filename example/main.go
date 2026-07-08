// Command example lists the three registered provider shims (claude, codex,
// gemini) and shows each one's binary, default model, resume convention, and
// resume support — all read through the single Shim interface instead of a
// switch on provider name. Run it with:
//
//	go run ./example
package main

import (
	"fmt"

	providershim "github.com/hairglasses-studio/provider-shim"
)

func main() {
	registry := providershim.DefaultRegistry()

	for _, p := range registry.Providers() {
		shim, _ := registry.Get(p)
		fmt.Printf("%s: binary=%s default_model=%s resume=%v resume_args=%v\n",
			shim.Provider(), shim.Binary(), shim.DefaultModel(),
			shim.SupportsResume(), shim.ResumeArgs("sess-123"))

		if matrix, ok := shim.CapabilityMatrix(); ok {
			fmt.Printf("  project_instructions=%s mcp_client=%s\n",
				matrix.ProjectInstructions, matrix.Capabilities[providershim.CapabilityMCPClient].Support)
		}
	}
}
