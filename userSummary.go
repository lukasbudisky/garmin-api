package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type userSummary interface {
	Daily(date string) (*json.RawMessage, error)
	Hydration(start time.Time, end time.Time) (*json.RawMessage, error)
}

type userSummaryClient struct {
	auth *auth
}

func (u *userSummaryClient) Daily(date string) (*json.RawMessage, error) {

	parseLayout := "2006-01-02"
	parsedTime, err := time.Parse(parseLayout, date)
	if err != nil {
		return nil, fmt.Errorf("cannot parse time and date: %v", err)
	}
	url := fmt.Sprintf("%s://%s%s", protocol, garmin_url, endpoint_daily_user_summary)

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	query := request.URL.Query()
	query.Add("calendarDate", parsedTime.Format(parseLayout))
	request.URL.RawQuery = query.Encode()

	u.auth.addHeader(request)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if err = httpStatusCodeError("get daily hrv data", response); err != nil {
		return nil, err
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot parse hrv data: %v", err)
	}

	return (*json.RawMessage)(&responseData), nil
}

func (u *userSummaryClient) Hydration(start time.Time, end time.Time) (*json.RawMessage, error) {
	formatLayout := "2006-01-02"

	startDate := fmt.Sprintf("%v", start.Format(formatLayout))
	endDate := fmt.Sprintf("%v", end.Format(formatLayout))

	url := fmt.Sprintf("%s://%s%s/%s/%s", protocol, garmin_url, endpoint_hydratation, startDate, endDate)

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	u.auth.addHeader(request)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if err = httpStatusCodeError("get hydration data", response); err != nil {
		return nil, err
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot parse hydration response data: %v", err)
	}

	return (*json.RawMessage)(&responseData), nil
}
