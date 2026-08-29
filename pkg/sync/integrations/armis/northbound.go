/*
 * Copyright 2025 Carver Automation Corporation.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package armis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// SweepResult represents a network sweep result from ServiceRadar
type SweepResult struct {
	IP           string    `json:"ip"`
	Available    bool      `json:"available"`
	ResponseTime float64   `json:"response_time_ms,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
	Port         int       `json:"port,omitempty"`
	Protocol     string    `json:"protocol,omitempty"`
	Error        string    `json:"error,omitempty"`
}

// NorthboundClient handles sending data from ServiceRadar to Armis
type NorthboundClient struct {
	BaseURL     string
	APIKey      string
	HTTPClient  *http.Client
	QueryAPIURL string // ServiceRadar Query API URL
	QueryAPIKey string // ServiceRadar API Key
}

// NewNorthboundClient creates a new client for north-bound integration
func NewNorthboundClient(baseURL, apiKey, queryAPIURL, queryAPIKey string) *NorthboundClient {
	return &NorthboundClient{
		BaseURL:     baseURL,
		APIKey:      apiKey,
		QueryAPIURL: queryAPIURL,
		QueryAPIKey: queryAPIKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// QuerySweepResults queries ServiceRadar for network sweep results using SRQL
func (n *NorthboundClient) QuerySweepResults(ctx context.Context, query string) ([]SweepResult, error) {

	log.Printf("querySweepResults: Executing SRQL query: %s", query)

	// Prepare the SRQL query request
	queryRequest := map[string]interface{}{
		"query": query,
		"limit": 1000, // Adjust as needed
	}

	jsonData, err := json.Marshal(queryRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query request: %w", err)
	}

	// Create the HTTP request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.QueryAPIURL+"/api/query", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create query request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", n.QueryAPIKey)

	// Execute the request
	resp, err := n.HTTPClient.Do(req)
	// Log the request details
	log.Printf("Sending SRQL query to %s: %s", n.QueryAPIURL, query)
	log.Println("Request Headers:", req.Header)
	log.Println("Request Body:", string(jsonData))

	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("query failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var queryResponse struct {
		Results    []map[string]interface{} `json:"results"`
		Pagination struct {
			NextCursor string `json:"next_cursor,omitempty"`
			PrevCursor string `json:"prev_cursor,omitempty"`
			Limit      int    `json:"limit"`
		} `json:"pagination"`
		Error string `json:"error,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&queryResponse); err != nil {
		return nil, fmt.Errorf("failed to decode query response: %w", err)
	}

	if queryResponse.Error != "" {
		return nil, fmt.Errorf("query error: %s", queryResponse.Error)
	}

	// Convert results to SweepResult structs
	return n.convertToSweepResults(queryResponse.Results)
}

// convertToSweepResults converts raw query results to SweepResult structs
func (n *NorthboundClient) convertToSweepResults(results []map[string]interface{}) ([]SweepResult, error) {
	sweepResults := make([]SweepResult, 0, len(results))

	for _, result := range results {
		sr := SweepResult{}

		// Extract fields from the result map
		if ip, ok := result["ip"].(string); ok {
			sr.IP = ip
		}

		if available, ok := result["available"].(bool); ok {
			sr.Available = available
		}

		if responseTime, ok := result["response_time_ms"].(float64); ok {
			sr.ResponseTime = responseTime
		}

		if port, ok := result["port"].(float64); ok {
			sr.Port = int(port)
		}

		if protocol, ok := result["protocol"].(string); ok {
			sr.Protocol = protocol
		}

		if errMsg, ok := result["error"].(string); ok {
			sr.Error = errMsg
		}

		// Handle timestamp
		if ts, ok := result["timestamp"].(string); ok {
			if parsedTime, err := time.Parse(time.RFC3339, ts); err == nil {
				sr.Timestamp = parsedTime
			}
		}

		sweepResults = append(sweepResults, sr)
	}

	return sweepResults, nil
}

// GetRecentSweepResults queries for sweep results from the last N hours
func (n *NorthboundClient) GetRecentSweepResults(ctx context.Context, hours int) ([]SweepResult, error) {
	// Build SRQL query for recent results
	query := fmt.Sprintf("show sweep_results where timestamp > '%s' and available = true",
		time.Now().Add(-time.Duration(hours)*time.Hour).Format(time.RFC3339))

	log.Printf("Querying sweep results with: %s", query)

	return n.QuerySweepResults(ctx, query)
}

// GetTodaysSweepResults queries for today's sweep results
func (n *NorthboundClient) GetTodaysSweepResults(ctx context.Context) ([]SweepResult, error) {
	query := "show sweep_results where date(timestamp) = TODAY"
	log.Printf("Querying today's sweep results")

	return n.QuerySweepResults(ctx, query)
}

// GetSweepResultsByIPRange queries for sweep results within a specific IP range
func (n *NorthboundClient) GetSweepResultsByIPRange(ctx context.Context, startIP, endIP string) ([]SweepResult, error) {
	// Note: This assumes your SRQL supports BETWEEN for IP addresses
	// You might need to adjust based on your actual SRQL capabilities
	query := fmt.Sprintf("show sweep_results where ip between '%s' and '%s'", startIP, endIP)
	log.Printf("Querying sweep results for IP range %s to %s", startIP, endIP)

	return n.QuerySweepResults(ctx, query)
}

// PrepareArmisDeviceUpdate prepares sweep results for updating devices in Armis
func (n *NorthboundClient) PrepareArmisDeviceUpdate(sweepResults []SweepResult) []map[string]interface{} {
	updates := make([]map[string]interface{}, 0, len(sweepResults))

	for _, result := range sweepResults {
		update := map[string]interface{}{
			"ipAddress":    result.IP,
			"isReachable":  result.Available,
			"lastSeenTime": result.Timestamp.Unix(),
			"customAttributes": map[string]interface{}{
				"serviceradar_sweep_time":     result.Timestamp.Format(time.RFC3339),
				"serviceradar_response_time":  result.ResponseTime,
				"serviceradar_last_available": result.Available,
			},
		}

		if result.Port > 0 {
			update["customAttributes"].(map[string]interface{})["serviceradar_last_port"] = result.Port
		}

		if result.Protocol != "" {
			update["customAttributes"].(map[string]interface{})["serviceradar_last_protocol"] = result.Protocol
		}

		updates = append(updates, update)
	}

	return updates
}

// TODO: Implement SendToArmis method when ready
// func (n *NorthboundClient) SendToArmis(ctx context.Context, updates []map[string]interface{}) error {
//     // This will be implemented when you're ready to send data to Armis
//     // It will involve calling the Armis API to update device information
//     return nil
// }
