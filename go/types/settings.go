package types

// Settings mirrors src/types/settings.ts. Optional booleans use *bool so that
// unset fields are omitted from RTDB writes instead of being coerced to false.
type Settings struct {
	LSL             *bool `json:"lsl,omitempty"`
	OSC             *bool `json:"osc,omitempty"`
	SupportAccess   *bool `json:"supportAccess,omitempty"`
	ActivityLogging *bool `json:"activityLogging,omitempty"`
	ResearchProgram *bool `json:"researchProgram,omitempty"`
}
