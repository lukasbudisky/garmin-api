package api

type GarminClient struct {
	auth        *auth
	Activity    activity
	Sleep       sleep
	Hrv         hrv
	UserSummary userSummary
	Wellness    wellness
	FitnessAge  fitnessAge
}

func NewGarminClient(token string) *GarminClient {
	auth := auth{
		token: token,
	}

	gc := GarminClient{
		auth: &auth,

		Activity: &activityClient{
			auth: &auth,
		},
		Sleep: &sleepClient{
			auth: &auth,
		},
		Hrv: &hrvClient{
			auth: &auth,
		},
		UserSummary: &userSummaryClient{
			auth: &auth,
		},
		Wellness: &wellnessClient{
			auth: &auth,
		},
		FitnessAge: &fitnessAgeClient{
			auth: &auth,
		},
	}

	return &gc
}
