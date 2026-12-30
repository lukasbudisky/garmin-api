package api

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type auth struct {
	token *string
}

func GetAccessToken(apiKey string) (*string, error) {
	url := fmt.Sprintf("%s://%s%s", protocol, garmin_url, endpoint_get_api_key)

	log.Println("garmin authentification")
	request, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create authentification request: %v", err)
	}
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Authorization", fmt.Sprintf("ApiKey %s", apiKey))

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("cannot call authentification request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusOK {
		log.Printf("authentification success http_status: %d\n", response.StatusCode)
	} else {

		return nil, fmt.Errorf("cannot get authentification token http_status: %d", response.StatusCode)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse authentification data: %v", err)
	}

	token := string(responseData)

	return &token, nil
}

func AuthWithTokenRefresh(frequency time.Duration, apiKey *string, ctx context.Context) *GarminClient {
	var gc GarminClient
	token := make(chan string)

	go func(frequency time.Duration, token chan<- string, apiKey *string, garminClient *GarminClient, ctx context.Context) {
		tok, err := GetAccessToken(*apiKey)
		if err != nil {
			log.Fatal(err)
		}

		*garminClient = *NewGarminClient(tok)

		expired := time.After(frequency)

		for {
			select {
			case token <- *tok:
			case <-expired:
				log.Println("token refresh start")
				tok, err := GetAccessToken(*apiKey)
				if err != nil {
					log.Fatal(err)
				}
				expired = time.After(frequency)
				garminClient.auth.token = tok
			case <-ctx.Done():
				return
			}
		}
	}(frequency, token, apiKey, &gc, ctx)

	return &gc
}
