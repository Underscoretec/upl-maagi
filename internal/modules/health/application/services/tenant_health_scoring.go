package services

// Pure scoring functions — the health-dimension math, separated from DB access so
// it is unit-testable without a database. The calculate*Score methods fetch metrics
// via the store, then delegate here. Kept behaviourally identical to the original
// inline math (which the removed sqlmock tests covered).

// scorePerformance maps API-call metrics (last 24h) to a 0-100 performance score.
// No calls → a neutral 75 (no signal).
func scorePerformance(totalCalls, successfulCalls int64, avgResponseMs float64) int {
	if totalCalls == 0 {
		return 75
	}
	successScore := int(float64(successfulCalls) / float64(totalCalls) * 50)

	responseScore := 50
	switch rt := avgResponseMs; {
	case rt < 100:
		responseScore = 50
	case rt < 200:
		responseScore = 45
	case rt < 300:
		responseScore = 40
	case rt < 500:
		responseScore = 30
	default:
		responseScore = int(50 - (rt-500)/20)
		if responseScore < 0 {
			responseScore = 0
		}
	}

	final := successScore + responseScore
	if final > 100 {
		final = 100
	}
	if final < 0 {
		final = 0
	}
	return final
}

// scoreActivity maps user-activity counts to a 0-100 activity score.
// No users → a low 40.
func scoreActivity(totalUsers, active24h, active7d int64) int {
	if totalUsers == 0 {
		return 40
	}
	activityScore := int(float64(active7d) / float64(totalUsers) * 60)
	engagementScore := int(float64(active24h) / float64(totalUsers) * 40)
	final := activityScore + engagementScore
	if final > 100 {
		final = 100
	}
	return final
}

// scoreSecurity maps security-event counts to a 0-100 security score (fewer → higher).
func scoreSecurity(failed24h, suspicious7d, violations7d int64) int {
	score := 100
	switch {
	case failed24h > 50:
		score -= 30
	case failed24h > 20:
		score -= 20
	case failed24h > 10:
		score -= 10
	case failed24h > 5:
		score -= 5
	}
	switch {
	case suspicious7d > 10:
		score -= 40
	case suspicious7d > 5:
		score -= 25
	case suspicious7d > 2:
		score -= 15
	case suspicious7d > 0:
		score -= 5
	}
	switch {
	case violations7d > 20:
		score -= 30
	case violations7d > 10:
		score -= 20
	case violations7d > 5:
		score -= 10
	}
	if score < 0 {
		score = 0
	}
	return score
}

// scoreBusiness maps portfolio/transaction counts to a 0-100 business score.
func scoreBusiness(properties, activeLeases, payments30d int64) int {
	score := 0
	switch {
	case properties >= 100:
		score += 40
	case properties >= 50:
		score += 35
	case properties >= 20:
		score += 30
	case properties >= 10:
		score += 25
	case properties >= 5:
		score += 20
	case properties >= 1:
		score += 15
	default:
		score += 5
	}
	if properties > 0 {
		score += int(float64(activeLeases) / float64(properties) * 30)
	}
	switch {
	case payments30d >= 100:
		score += 30
	case payments30d >= 50:
		score += 25
	case payments30d >= 20:
		score += 20
	case payments30d >= 10:
		score += 15
	case payments30d >= 5:
		score += 10
	case payments30d >= 1:
		score += 5
	}
	if score > 100 {
		score = 100
	}
	return score
}
