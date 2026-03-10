package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type APIError struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// Error : Implement the error interface for APIError
func (ae APIError) Error() string {
	return fmt.Sprintf("Code: %d, Message: %s", ae.Code, ae.Message)
}

type HttpClient struct {
	*http.Client
	BaseURL string
}

func NewHtttpClient(baseURL string, timeout time.Duration) *HttpClient {
	return &HttpClient{
		Client: &http.Client{
			Timeout: timeout,
			// Transport: &http.Transport{
			// 	// Skip SSL verification
			// 	TLSClientConfig:    &tls.Config{InsecureSkipVerify: true},
			// 	MaxIdleConns:       10,
			// 	IdleConnTimeout:    30 * time.Second,
			// 	DisableCompression: false,
			// },
		},
		BaseURL: baseURL,
	}
}

func (c *HttpClient) Get(endpoint string, headers map[string]string, result interface{}) error {
	req, err := http.NewRequest(http.MethodGet, c.BaseURL+endpoint, nil)
	if err != nil {
		return err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	return handleResponse(resp, result)
}

func (c *HttpClient) Post(
	endpoint string,
	headers map[string]string,
	payload interface{},
	result interface{},
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.BaseURL+endpoint, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", ApplicationJSON)

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	return handleResponse(resp, result)
}

func (c *HttpClient) Put(
	endpoint string,
	headers map[string]string,
	payload interface{},
	result interface{},
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPut, c.BaseURL+endpoint, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", ApplicationJSON)

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	return handleResponse(resp, result)
}

func (c *HttpClient) Delete(endpoint string, headers map[string]string, result interface{}) error {
	req, err := http.NewRequest(http.MethodDelete, c.BaseURL+endpoint, nil)
	if err != nil {
		return err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	return handleResponse(resp, result)
}

func (c *HttpClient) Patch(
	endpoint string,
	headers map[string]string,
	payload interface{},
	result interface{},
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPatch, c.BaseURL+endpoint, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", ApplicationJSON)

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	return handleResponse(resp, result)
}

func handleResponse(resp *http.Response, result interface{}) error {
	defer resp.Body.Close()

	switch resp.StatusCode / 100 {
	case 2, 3: // 2xx (Success) or 3xx (Redirection)
		if result != nil {
			if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
				return fmt.Errorf("failed to decode successful response: %v", err)
			}
		}
		return nil
	case 4, 5: // 4xx (Client errors) or 5xx (Server errors)
		var apiError APIError
		if err := json.NewDecoder(resp.Body).Decode(&apiError); err != nil {
			return fmt.Errorf(
				"HTTP error (status: %s). Failed to decode error response: %v",
				resp.Status,
				err,
			)
		}
		if apiError.Message == "" {
			apiError.Message = resp.Status
		}
		return apiError
	default:
		return fmt.Errorf("unexpected status code: %d. Status: %s", resp.StatusCode, resp.Status)
	}
}

/* Refer for usage!
client := utils.NewHtttpClient("https://api.example.com/", 10*time.Second)
var response map[string]interface{}

// GET
if err := client.Get("/some-endpoint", map[string]string{}, &response); err != nil {
	fmt.Println("Error during GET:", err)
} else {
	fmt.Printf("GET response: %+v\n", response)
	response = nil // Clearing the map for next use
}

// POST example:
somePayload := map[string]string{
	"key": "value",
}
if err := client.Post("/some-endpoint", map[string]string{}, somePayload, &response); err != nil {
	fmt.Println("Error during POST:", err)
} else {
	fmt.Printf("POST response: %+v\n", response)
	response = nil // Clearing the map for next use
}

// PUT example:
updatedPayload := map[string]string{
	"updatedKey": "updatedValue",
}
if err := client.Put("/some-endpoint", map[string]string{}, updatedPayload, &response); err != nil {
	fmt.Println("Error during PUT:", err)
} else {
	fmt.Printf("PUT response: %+v\n", response)
	response = nil // Clearing the map for next use
}

// DELETE example:
if err := client.Delete("/some-endpoint", map[string]string{}, &response); err != nil {
	fmt.Println("Error during DELETE:", err)
} else {
	fmt.Printf("DELETE response: %+v\n", response)
}
*/
