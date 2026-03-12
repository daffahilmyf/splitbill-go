package logging

import "regexp"

var (
    emailRE = regexp.MustCompile(`([a-zA-Z0-9._%+\-]+)@([a-zA-Z0-9.\-]+)\.[a-zA-Z]{2,}`)
    tokenRE = regexp.MustCompile(`(?i)(bearer\s+)?[a-z0-9\-_.=]{20,}`)
)

func RedactPII(input string) string {
    redacted := emailRE.ReplaceAllString(input, "[redacted-email]")
    redacted = tokenRE.ReplaceAllString(redacted, "[redacted-token]")
    return redacted
}
