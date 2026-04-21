package constants

import "fmt"

const (
	// ? stands for userID
	RateLimitKeyTemplate = "rate-limit:?"
)

func RateLimitKey(userID string) string {
	return fmt.Sprintf("rate-limit:%s", userID)
}

func RateLimitKeyPattern() string {
	return "rate-limit:*"
}
