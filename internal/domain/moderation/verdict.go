package moderation

// Verdict is what the moderator concludes about a report.
type Verdict string

const (
	VerdictInconclusive Verdict = "inconclusive"
	VerdictPositive     Verdict = "positive"
	VerdictNegative     Verdict = "negative"
)

func (Verdict) Values() []string {
	return []string{
		string(VerdictInconclusive),
		string(VerdictPositive),
		string(VerdictNegative),
	}
}
