package api

const (
	// ----
	// Base
	// ----
	protocol   = "https"
	garmin_url = "personal.connectapi.garmin.com"

	// ----------------
	// Garmin Endpoints
	// ----------------

	// Api Key Endpoint
	endpoint_get_api_key = "/personalapitoken-service/personal-api/personal-api-key/token"

	// Search activities endpoint
	endpoint_search_activities = "/activitylist-service/activities/search/activities"

	// Get activity by ID endpoint
	endpoint_activity = "/activity-service/activity"

	// Daily sleep endpoint
	endpoint_daily_sleep = "/sleep-service/sleep/dailySleep"

	// Daily HRV endpoint
	endpoint_daily_hrv = "/hrv-service/hrv"

	// Daily user summary endpoint
	endpoint_daily_user_summary = "/usersummary-service/usersummary/daily"

	// Daily user summary endpoint
	endpoint_hydratation = "/usersummary-service/stats/hydration/daily"

	// Daily Heart Rate
	endpoint_daily_heart_rate = "/wellness-service/wellness/dailyHeartRate"

	// User fitness age
	endpoint_fitness_age = "/fitnessage-service/fitnessage/v2"
)
