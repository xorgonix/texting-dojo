package security

import "strings"

// ModerationVerdict is the outcome of screening user input before it reaches
// the LLM engine.
type ModerationVerdict struct {
	Blocked bool
	Reason  string
}

// harassmentTerms lists explicit abuse patterns that violate the platform's
// conduct rules. Matching is deliberately conservative: only unambiguous
// hostile language blocks the turn; everything else is left to the persona's
// own boundary fallback behaviour.
var harassmentTerms = []string{
	"kill yourself",
	"kys",
	"go die",
	"you should be raped",
	"i will find you",
	"i'll hurt you",
	"i will hurt you",
	"worthless slut",
	"stupid bitch",
	"piece of shit human",
}

// ModerateInput screens a user message for severe conduct violations.
func ModerateInput(content string) ModerationVerdict {
	normalized := strings.ToLower(strings.Join(strings.Fields(content), " "))
	for _, term := range harassmentTerms {
		if strings.Contains(normalized, term) {
			return ModerationVerdict{
				Blocked: true,
				Reason:  "This message violates the platform conduct rules. Personas are practice partners, not targets for abuse.",
			}
		}
	}
	return ModerationVerdict{}
}
