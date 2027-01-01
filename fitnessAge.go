package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type fitnessAge interface {
	Get(date string) (*json.RawMessage, error)
}

type fitnessAgeClient struct {
	auth *auth
}

func (f *fitnessAgeClient) Get(date string) (*json.RawMessage, error) {

	parseLayout := "2006-01-02"
	parsedTime, err := time.Parse(parseLayout, date)
	if err != nil {
		return nil, fmt.Errorf("cannot parse time and date: %v", err)
	}
	url := fmt.Sprintf("%s://%s%s/%s", protocol, garmin_url, endpoint_fitness_age, parsedTime)

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	f.auth.addHeader(request)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if err = httpStatusCodeError("get fitness age", response); err != nil {
		return nil, err
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot parse fitness age: %v", err)
	}

	return (*json.RawMessage)(&responseData), nil
}
