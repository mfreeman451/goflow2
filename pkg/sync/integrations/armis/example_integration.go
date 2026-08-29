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
	"fmt"
	"log"
	"time"
)

// ExampleNorthboundIntegration demonstrates how to use the northbound client
// to query sweep results and prepare them for Armis
func ExampleNorthboundIntegration() {
	// Configuration
	armisBaseURL := "https://api.armis.com"
	armisAPIKey := "your-armis-api-key"
	serviceRadarURL := "http://localhost:8080" // Your ServiceRadar API URL
	serviceRadarAPIKey := "your-serviceradar-api-key"

	// Create the northbound client
	client := NewNorthboundClient(
		armisBaseURL,
		armisAPIKey,
		serviceRadarURL,
		serviceRadarAPIKey,
	)

	ctx := context.Background()

	// Example 1: Get today's sweep results
	log.Println("Fetching today's sweep results...")
	todayResults, err := client.GetTodaysSweepResults(ctx)
	if err != nil {
		log.Printf("Error fetching today's results: %v", err)
	} else {
		log.Printf("Found %d sweep results for today", len(todayResults))
		for _, result := range todayResults {
			log.Printf("  IP: %s, Available: %t, Response Time: %.2fms",
				result.IP, result.Available, result.ResponseTime)
		}
	}

	// Example 2: Get recent sweep results (last 4 hours)
	log.Println("\nFetching sweep results from last 4 hours...")
	recentResults, err := client.GetRecentSweepResults(ctx, 4)
	if err != nil {
		log.Printf("Error fetching recent results: %v", err)
	} else {
		log.Printf("Found %d sweep results from last 4 hours", len(recentResults))
	}

	// Example 3: Custom SRQL query
	log.Println("\nExecuting custom SRQL query...")
	customQuery := "show sweep_results where available = false and date(timestamp) = TODAY"
	failedSweeps, err := client.QuerySweepResults(ctx, customQuery)
	if err != nil {
		log.Printf("Error executing custom query: %v", err)
	} else {
		log.Printf("Found %d failed sweeps today", len(failedSweeps))
	}

	// Example 4: Prepare data for Armis
	if len(todayResults) > 0 {
		log.Println("\nPreparing data for Armis...")
		armisUpdates := client.PrepareArmisDeviceUpdate(todayResults)
		log.Printf("Prepared %d device updates for Armis", len(armisUpdates))

		// Preview the first update
		if len(armisUpdates) > 0 {
			log.Printf("Sample update: %+v", armisUpdates[0])
		}

		// TODO: When ready, implement sending to Armis
		// err = client.SendToArmis(ctx, armisUpdates)
		// if err != nil {
		//     log.Printf("Error sending to Armis: %v", err)
		// }
	}
}

// RunPeriodicSync demonstrates a periodic sync pattern
func RunPeriodicSync(client *NorthboundClient, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)

			// Query recent results
			results, err := client.GetRecentSweepResults(ctx, 1) // Last hour
			if err != nil {
				log.Printf("Sync error: %v", err)
				cancel()
				continue
			}

			// Filter for significant changes (example logic)
			significantResults := filterSignificantResults(results)

			if len(significantResults) > 0 {
				// Prepare and send to Armis
				updates := client.PrepareArmisDeviceUpdate(significantResults)
				log.Printf("Syncing %d devices to Armis", len(updates))

				// TODO: Implement actual send
				// err = client.SendToArmis(ctx, updates)
			}

			cancel()
		}
	}
}

// filterSignificantResults filters results that should be synced to Armis
func filterSignificantResults(results []SweepResult) []SweepResult {
	filtered := make([]SweepResult, 0)

	for _, result := range results {
		// Example: Only sync if device availability changed or new device
		// In production, you'd compare with previous state
		if !result.Available || result.ResponseTime > 100 {
			filtered = append(filtered, result)
		}
	}

	return filtered
}

// QueryAndGroupBySubnet demonstrates advanced querying and grouping
func QueryAndGroupBySubnet(client *NorthboundClient) error {
	ctx := context.Background()

	// Query all results for today
	results, err := client.GetTodaysSweepResults(ctx)
	if err != nil {
		return fmt.Errorf("failed to query results: %w", err)
	}

	// Group by subnet (simplified - assumes /24)
	subnetMap := make(map[string][]SweepResult)
	for _, result := range results {
		// Extract subnet (simple implementation)
		subnet := getSubnet24(result.IP)
		subnetMap[subnet] = append(subnetMap[subnet], result)
	}

	// Report subnet statistics
	log.Println("Subnet Statistics:")
	for subnet, subnetResults := range subnetMap {
		available := 0
		totalResponseTime := 0.0

		for _, r := range subnetResults {
			if r.Available {
				available++
				totalResponseTime += r.ResponseTime
			}
		}

		avgResponseTime := 0.0
		if available > 0 {
			avgResponseTime = totalResponseTime / float64(available)
		}

		log.Printf("  Subnet %s: %d devices, %d available, avg response: %.2fms",
			subnet, len(subnetResults), available, avgResponseTime)
	}

	return nil
}

// getSubnet24 extracts the /24 subnet from an IP address (simplified)
func getSubnet24(ip string) string {
	// This is a simplified implementation
	// In production, use proper IP parsing
	parts := []byte(ip)
	lastDot := -1
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == '.' {
			lastDot = i
			break
		}
	}
	if lastDot > 0 {
		return string(parts[:lastDot]) + ".0/24"
	}
	return ip
}
