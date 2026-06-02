package handlers

const (
	freeRecommendationsLimit      = 10
	premiumRecommendationsDefault = 200
)

// recommendationLimit returns the SQL LIMIT for recommendation queries.
// Free users always get 10. Premium users default to 200; an explicit limit is honored as-is.
func recommendationLimit(isPremium bool, requested *int) (int, bool) {
	if !isPremium {
		return freeRecommendationsLimit, true
	}
	if requested == nil {
		return premiumRecommendationsDefault, true
	}
	if *requested < 1 {
		return 0, false
	}
	return *requested, true
}
