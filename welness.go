package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type wellness interface {
	DailyHeartRate(date string) (*json.RawMessage, error)
}

type wellnessClient struct {
	auth *auth
}

func (w *wellnessClient) DailyHeartRate(date string) (*json.RawMessage, error) {

	parseLayout := "2006-01-02"
	parsedTime, err := time.Parse(parseLayout, date)
	if err != nil {
		return nil, fmt.Errorf("cannot parse time and date: %v", err)
	}
	url := fmt.Sprintf("%s://%s%s", protocol, garmin_url, endpoint_daily_heart_rate)

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	query := request.URL.Query()
	query.Add("date", parsedTime.Format(parseLayout))
	request.URL.RawQuery = query.Encode()

	w.auth.addHeader(request)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if err = httpStatusCodeError("get daily heart rate data", response); err != nil {
		return nil, err
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot parse daily heart rate data: %v", err)
	}

	return (*json.RawMessage)(&responseData), nil
}
