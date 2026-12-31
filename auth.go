package api

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

type auth struct {
	mu    sync.RWMutex
	token string
}

func GetAccessToken(ctx context.Context, apiKey string) (string, error) {
	context, cancel := context.WithTimeout(ctx, time.Duration(60*time.Second))
	defer cancel()

	url := fmt.Sprintf("%s://%s%s", protocol, garmin_url, endpoint_get_api_key)

	log.Println("garmin authentification")
	request, err := http.NewRequestWithContext(context, http.MethodPost, url, nil)
	if err != nil {
		return "", fmt.Errorf("cannot create authentification request: %v", err)
	}
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Authorization", fmt.Sprintf("ApiKey %s", apiKey))

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("cannot call authentification request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusOK {
		log.Printf("authentification success http_status: %d\n", response.StatusCode)
	} else {

		return "", fmt.Errorf("cannot get authentification token http_status: %d", response.StatusCode)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("failed to parse authentification data: %v", err)
	}

	token := string(responseData)

	return token, nil
}

func AuthWithTokenRefresh(frequency time.Duration, apiKey *string, ctx context.Context) (*GarminClient, error) {
	var gc *GarminClient

	tok, err := GetAccessToken(ctx, *apiKey)
	if err != nil {
		log.Fatal(err)
	}

	if apiKey == nil {
		return nil, fmt.Errorf("apiKey cannot be nil")
	}

	if frequency <= 0 && frequency >= 24*time.Hour {
		return nil, fmt.Errorf("token refresh needs to be less more than 0 and less than 24 hours")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	gc = NewGarminClient(tok)

	go func() {

		timer := time.NewTimer(frequency)
		defer timer.Stop()

		for {
			select {
			case <-timer.C:
				log.Println("token refresh start")
				tok, err := GetAccessToken(ctx, *apiKey)
				if err != nil {
					log.Printf("token refresh failed: %v", err)
					timer.Reset(10 * time.Second)
					continue
				}

				gc.auth.mu.Lock()
				gc.auth.token = tok
				gc.auth.mu.Unlock()

				timer.Reset(frequency)

			case <-ctx.Done():
				log.Println("token refresh stop")
				return
			}

		}
	}()

	return gc, nil
}
