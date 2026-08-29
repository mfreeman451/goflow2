# Armis Northbound Integration

This package provides northbound integration functionality to query ServiceRadar sweep results and prepare them for sending to Armis.

## Overview

The northbound integration allows you to:
1. Query network sweep results from ServiceRadar using SRQL (ServiceRadar Query Language)
2. Process and transform the results
3. Prepare the data for updating device information in Armis
4. (Future) Send the updates to Armis API

## Usage

### Basic Setup

```go
import "github.com/carverauto/serviceradar/pkg/sync/integrations/armis"

// Create the northbound client
client := armis.NewNorthboundClient(
    "https://api.armis.com",        // Armis API URL
    "your-armis-api-key",           // Armis API Key
    "http://localhost:8080",        // ServiceRadar API URL
    "your-serviceradar-api-key",    // ServiceRadar API Key
)
```

### Querying Sweep Results

#### Get Today's Results
```go
results, err := client.GetTodaysSweepResults(ctx)
if err != nil {
    log.Printf("Error: %v", err)
}
```

#### Get Recent Results
```go
// Get results from last 4 hours
results, err := client.GetRecentSweepResults(ctx, 4)
```

#### Custom SRQL Query
```go
// Find all unavailable devices today
query := "show sweep_results where available = false and date(timestamp) = TODAY"
results, err := client.QuerySweepResults(ctx, query)
```

### SRQL Query Examples

The integration uses SRQL to query sweep results. Here are some useful queries:

```sql
-- Get all sweep results for today
show sweep_results where date(timestamp) = TODAY

-- Get available devices from last hour
show sweep_results where timestamp > '2025-01-20T14:00:00Z' and available = true

-- Get results for specific subnet (if IP range queries are supported)
show sweep_results where ip between '192.168.1.0' and '192.168.1.255'

-- Get failed sweeps with specific error
show sweep_results where available = false and error contains 'timeout'

-- Get results ordered by response time
show sweep_results where available = true order by response_time_ms desc limit 100
```

### Processing Results

The sweep results contain the following information:

```go
type SweepResult struct {
    IP           string    // IP address of the device
    Available    bool      // Whether the device responded
    ResponseTime float64   // Response time in milliseconds
    Timestamp    time.Time // When the sweep was performed
    Port         int       // Port number (if port scan)
    Protocol     string    // Protocol used (tcp, icmp, etc.)
    Error        string    // Error message if sweep failed
}
```

### Preparing Data for Armis

Transform sweep results into Armis device updates:

```go
armisUpdates := client.PrepareArmisDeviceUpdate(sweepResults)
```

This creates device update objects with:
- IP address
- Reachability status
- Last seen timestamp
- Custom attributes including:
  - `serviceradar_sweep_time`: Timestamp of the sweep
  - `serviceradar_response_time`: Response time in ms
  - `serviceradar_last_available`: Availability status
  - `serviceradar_last_port`: Port (if applicable)
  - `serviceradar_last_protocol`: Protocol used

## Integration Patterns

### Periodic Sync

```go
// Sync every 30 minutes
go armis.RunPeriodicSync(client, 30*time.Minute)
```

### Event-Driven Sync

```go
// Sync when significant changes are detected
results, _ := client.GetRecentSweepResults(ctx, 1)
significantResults := filterForChanges(results, previousState)
if len(significantResults) > 0 {
    updates := client.PrepareArmisDeviceUpdate(significantResults)
    // Send to Armis when implemented
}
```

### Batch Processing

```go
// Process in batches for large networks
for subnet := range subnets {
    query := fmt.Sprintf("show sweep_results where ip contains '%s'", subnet)
    results, _ := client.QuerySweepResults(ctx, query)
    // Process batch...
}
```

## Future Enhancements

1. **Send to Armis**: Implement the actual API calls to update devices in Armis
2. **State Tracking**: Track previous device states to only send changes
3. **Retry Logic**: Add retry mechanisms for failed API calls
4. **Metrics**: Add metrics for monitoring sync performance
5. **Filtering**: Add configurable filters for which devices to sync

## Error Handling

The client returns errors for:
- Network failures
- Invalid SRQL queries
- API authentication issues
- Malformed responses

Always check for errors and implement appropriate retry logic for production use.

## Testing

Run the tests with:
```bash
go test ./pkg/sync/integrations/armis -v
```

The test suite includes:
- Query execution tests
- Response parsing tests
- Error handling tests
- Data transformation tests
