// Package check compares the files of all environments with the schema and
// with each other.
package check

// Levels of findings.
const (
	Bad  = "bad"  // it will not start, or start wrong
	Warn = "warn" // it is likely a mistake
	Info = "info"
)

// Code is an entry of the catalog.
type Code struct {
	Code  string `json:"code"`
	Level string `json:"level"`
	Title string `json:"title"`
	Why   string `json:"why"`
	Fix   string `json:"fix"`
}

// Codes lists everything that is looked for.
var Codes = []Code{
	{"unreadable", Bad, "A file cannot be read", "Whatever reads it at the start will stop at the same place.", "Mend the line that is named."},
	{"no-file", Bad, "A file is missing", "The environment is judged without it, so other findings may follow from this one.", "Add the file, or end its name in the schema with a question mark if it may be missing."},
	{"missing", Bad, "A required setting is not set", "The program finds out at the start, or later at the first use.", "Set it, give it a default, or limit the rule with only."},
	{"empty", Bad, "A required setting is empty", "An empty text passes many checks and fails at the first use.", "Give it a value."},
	{"wrong-type", Bad, "The value has another type", "It is refused at the start or turned into something nobody meant.", "Write the value as the type asks, or change the type."},
	{"not-allowed", Bad, "The value is none of those allowed", "Programs often fall back to a default without a word.", "Use one of the values, or add this one to the schema."},
	{"out-of-range", Bad, "The value is too small or too large", "The limits are there because something breaks beyond them.", "Change the value, or the limits."},
	{"no-match", Bad, "The value does not match the pattern", "It has another shape than what reads it expects.", "Change the value, or the pattern."},
	{"not-same", Bad, "A value differs that has to be the same", "The schema says that all environments share it.", "Use one value everywhere, best in a common file."},
	{"not-different", Bad, "Environments share a value that has to differ", "Two of them would write to the same place.", "Give each environment its own value."},
	{"duplicate-key", Bad, "A setting is written twice in one file", "Only the last one counts, and some readers refuse the file.", "Remove one of the two."},
	{"extra-key", Bad, "A setting without a rule, where the schema refuses them", "Nobody knows what it is for, or its name has a slip.", "Add a rule, mend the name or remove it."},
	{"shared-secret", Warn, "Two environments share a secret", "Whoever has the one for tests has the live one, too.", "Make a new secret for each environment."},
	{"placeholder", Warn, "A value that was meant to be replaced", "It came from an example and was never filled in.", "Put in the real value."},
	{"short-secret", Warn, "A short secret in a live environment", "Less than 12 letters can be guessed.", "Use a long random value."},
	{"loopback", Warn, "A live environment points at its own machine", "It often comes from a file for development.", "Name the real host, or allow it in the schema with example set to that value."},
	{"yaml-trap", Warn, "A value that YAML readers do not agree on", "One reads a text where another reads true, or a number.", "Put it in quotes."},
	{"unresolved", Warn, "A variable that is not set above", "It is left as it is written or becomes empty.", "Set the variable first, or put the value in single quotes if the $ is part of it."},
	{"unknown-key", Warn, "A setting without a rule", "Its name may have a slip, or it is left over.", "Mend the name, add a rule or remove it."},
	{"deprecated", Warn, "A setting that is on its way out", "The schema says what to use instead.", "Move to the new setting."},
	{"wrong-place", Warn, "A setting where it does not belong", "The schema limits it to other environments.", "Remove it here, or add the environment to only."},
	{"stray-space", Info, "Spaces around a value", "They are part of it and hard to see.", "Take them out."},
	{"repeated", Info, "A file sets the value again that it had", "The line does nothing now, but will hide a later change below it.", "Remove the upper one."},
	{"gap", Info, "Set in some environments only", "No rule says whether the others need it.", "Set it everywhere, or say in the schema where it belongs."},
}

func level(code string) string {
	for _, c := range Codes {
		if c.Code == code {
			return c.Level
		}
	}
	return Warn
}
