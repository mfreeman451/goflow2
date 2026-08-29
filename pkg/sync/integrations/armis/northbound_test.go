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
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNorthboundClient_QuerySweepResults(t *testing.T) {
	// Create a test server to mock the ServiceRadar API
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify the request
		assert.Equal(t, "/api/query", r.URL.Path)
		assert.Equal(t, "test-api-key", r.Header.Get("X-API-Key"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Decode the request body
		var reqBody map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		require.NoError(t, err)

		// Verify query
		query, ok := reqBody["query"].(string)
		require.True(t, ok)
		assert.Contains(t, query, "sweep_results")

		// Send mock response
		response := map[string]interface{}{
			"results": []map[string]interface{}{
				{
					"ip":               "192.168.1.1",
					"available":        true,
					"response_time_ms": 10.5,
					"timestamp":        time.Now().Format(time.RFC3339),
					"port":             22,
					"protocol":         "tcp",
				},
				{
					"ip":               "192.168.1.2",
					"available":        false,
					"response_time_ms": 0.0,
					"timestamp":        time.Now().Format(time.RFC3339),
					"error":            "timeout",
				},
			},
			"pagination": map[string]interface{}{
				"limit": 1000,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer testServer.Close()

	// Create client
	client := NewNorthboundClient(
		"https://armis.example.com",
		"armis-api-key",
		testServer.URL,
		"test-api-key",
	)

	// Test query
	ctx := context.Background()
	results, err := client.QuerySweepResults(ctx, "show sweep_results where available = true")
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Verify first result
	assert.Equal(t, "192.168.1.1", results[0].IP)
	assert.True(t, results[0].Available)
	assert.Equal(t, 10.5, results[0].ResponseTime)
	assert.Equal(t, 22, results[0].Port)
	assert.Equal(t, "tcp", results[0].Protocol)
	assert.Empty(t, results[0].Error)

	// Verify second result
	assert.Equal(t, "192.168.1.2", results[1].IP)
	assert.False(t, results[1].Available)
	assert.Equal(t, 0.0, results[1].ResponseTime)
	assert.Equal(t, "timeout", results[1].Error)
}

func TestNorthboundClient_GetTodaysSweepResults(t *testing.T) {
	// Create a test server
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Decode the request body
		var reqBody map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		require.NoError(t, err)

		// Verify the query contains TODAY
		query, ok := reqBody["query"].(string)
		require.True(t, ok)
		assert.Contains(t, query, "date(timestamp) = TODAY")

		// Send mock response
		response := map[string]interface{}{
			"results": []map[string]interface{}{
				{
					"ip":               "10.0.0.1",
					"available":        true,
					"response_time_ms": 5.2,
					"timestamp":        time.Now().Format(time.RFC3339),
				},
			},
			"pagination": map[string]interface{}{
				"limit": 1000,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer testServer.Close()

	// Create client
	client := NewNorthboundClient(
		"https://armis.example.com",
		"armis-api-key",
		testServer.URL,
		"test-api-key",
	)

	// Test query
	ctx := context.Background()
	results, err := client.GetTodaysSweepResults(ctx)
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "10.0.0.1", results[0].IP)
	assert.True(t, results[0].Available)
}

func TestNorthboundClient_GetRecentSweepResults(t *testing.T) {
	// Create a test server
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Decode the request body
		var reqBody map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		require.NoError(t, err)

		// Verify the query contains timestamp filter
		query, ok := reqBody["query"].(string)
		require.True(t, ok)
		assert.Contains(t, query, "timestamp >")
		assert.Contains(t, query, "available = true")

		// Send mock response
		response := map[string]interface{}{
			"results": []map[string]interface{}{
				{
					"ip":               "172.16.0.1",
					"available":        true,
					"response_time_ms": 15.3,
					"timestamp":        time.Now().Add(-1 * time.Hour).Format(time.RFC3339),
				},
				{
					"ip":               "172.16.0.2",
					"available":        true,
					"response_time_ms": 8.7,
					"timestamp":        time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
				},
			},
			"pagination": map[string]interface{}{
				"limit": 1000,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer testServer.Close()

	// Create client
	client := NewNorthboundClient(
		"https://armis.example.com",
		"armis-api-key",
		testServer.URL,
		"test-api-key",
	)

	// Test query for last 2 hours
	ctx := context.Background()
	results, err := client.GetRecentSweepResults(ctx, 2)
	require.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestNorthboundClient_PrepareArmisDeviceUpdate(t *testing.T) {
	// Create test sweep results
	now := time.Now()
	sweepResults := []SweepResult{
		{
			IP:           "192.168.1.100",
			Available:    true,
			ResponseTime: 12.5,
			Timestamp:    now,
			Port:         443,
			Protocol:     "tcp",
		},
		{
			IP:           "192.168.1.101",
			Available:    false,
			ResponseTime: 0,
			Timestamp:    now,
			Error:        "connection refused",
		},
	}

	client := NewNorthboundClient("", "", "", "")
	updates := client.PrepareArmisDeviceUpdate(sweepResults)

	require.Len(t, updates, 2)

	// Check first update
	update1 := updates[0]
	assert.Equal(t, "192.168.1.100", update1["ipAddress"])
	assert.True(t, update1["isReachable"].(bool))
	assert.Equal(t, now.Unix(), update1["lastSeenTime"])

	customAttrs1 := update1["customAttributes"].(map[string]interface{})
	assert.Equal(t, now.Format(time.RFC3339), customAttrs1["serviceradar_sweep_time"])
	assert.Equal(t, 12.5, customAttrs1["serviceradar_response_time"])
	assert.True(t, customAttrs1["serviceradar_last_available"].(bool))
	assert.Equal(t, 443, customAttrs1["serviceradar_last_port"])
	assert.Equal(t, "tcp", customAttrs1["serviceradar_last_protocol"])

	// Check second update
	update2 := updates[1]
	assert.Equal(t, "192.168.1.101", update2["ipAddress"])
	assert.False(t, update2["isReachable"].(bool))

	customAttrs2 := update2["customAttributes"].(map[string]interface{})
	assert.False(t, customAttrs2["serviceradar_last_available"].(bool))
	_, hasPort := customAttrs2["serviceradar_last_port"]
	assert.False(t, hasPort) // Should not have port for failed sweep
}

func TestNorthboundClient_QueryError(t *testing.T) {
	// Create a test server that returns an error
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		response := map[string]interface{}{
			"error": "Invalid query syntax",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer testServer.Close()

	// Create client
	client := NewNorthboundClient(
		"https://armis.example.com",
		"armis-api-key",
		testServer.URL,
		"test-api-key",
	)

	// Test query
	ctx := context.Background()
	_, err := client.QuerySweepResults(ctx, "invalid query")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "query failed with status 400")
}
