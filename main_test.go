package main

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		validate func(t *testing.T, output string, err error)
	}{
		{
			name: "no args - current time seconds",
			args: []string{},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch seconds, got: %s", output)
				}
				if epoch < 1000000000 {
					t.Errorf("Epoch seconds %d seems too small", epoch)
				}
			},
		},
		{
			name: "ns arg - current time nanoseconds",
			args: []string{"ns"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch nanoseconds, got: %s", output)
				}
				if epoch < 1000000000000000000 {
					t.Errorf("Epoch nanoseconds %d seems too small", epoch)
				}
			},
		},
		{
			name: "help flag",
			args: []string{"-h"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				if !strings.Contains(output, "tcon - Timestamp conversion utility") {
					t.Errorf("Expected help text, got: %s", output)
				}
			},
		},
		{
			name: "timestamp conversion seconds",
			args: []string{"2025-08-31 12:34:56"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch seconds, got: %s", output)
				}
				backToTimestamp := time.Unix(epoch, 0).Format(timeFormat)
				if backToTimestamp != "2025-08-31 12:34:56" {
					t.Errorf("Round trip failed: expected 2025-08-31 12:34:56, got %s", backToTimestamp)
				}
			},
		},
		{
			name: "timestamp conversion nanoseconds",
			args: []string{"2025-08-31 12:34:56", "ns"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch nanoseconds, got: %s", output)
				}
				backToTimestamp := time.Unix(0, epoch).Format(timeFormat)
				if backToTimestamp != "2025-08-31 12:34:56" {
					t.Errorf("Round trip failed: expected 2025-08-31 12:34:56, got %s", backToTimestamp)
				}
			},
		},
		{
			name: "epoch to timestamp conversion",
			args: []string{"1756668896"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				if output != "2025-08-31 12:34:56" {
					t.Errorf("Expected 2025-08-31 12:34:56, got %s", output)
				}
			},
		},
		{
			name: "natural language - 7 days ago",
			args: []string{"7 days ago"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch seconds, got: %s", output)
				}

				sevenDaysAgo := time.Now().AddDate(0, 0, -7)
				expectedEpoch := sevenDaysAgo.Unix()

				// Allow some tolerance for test execution time
				if abs(epoch-expectedEpoch) > 3600 {
					t.Errorf("Expected epoch around %d (7 days ago), got %d", expectedEpoch, epoch)
				}
			},
		},
		{
			name: "natural language - tomorrow",
			args: []string{"tomorrow"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch seconds, got: %s", output)
				}

				tomorrow := time.Now().AddDate(0, 0, 1)
				expectedEpoch := tomorrow.Unix()

				// Allow tolerance for different times within the day
				if abs(epoch-expectedEpoch) > 86400 {
					t.Errorf("Expected epoch around %d (tomorrow), got %d", expectedEpoch, epoch)
				}
			},
		},
		{
			name: "natural language with ns",
			args: []string{"yesterday", "ns"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch nanoseconds, got: %s", output)
				}

				if epoch < 1000000000000000000 {
					t.Errorf("Expected nanoseconds format, got %d", epoch)
				}
			},
		},
		{
			name: "ISO 8601 timestamp conversion seconds",
			args: []string{"2025-09-05T23:21:30Z"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch seconds, got: %s", output)
				}
				if epoch != 1757114490 {
					t.Errorf("Expected 1757114490, got %d", epoch)
				}
			},
		},
		{
			name: "ISO 8601 timestamp conversion nanoseconds",
			args: []string{"2025-09-05T23:21:30Z", "ns"},
			validate: func(t *testing.T, output string, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				epoch, parseErr := strconv.ParseInt(output, 10, 64)
				if parseErr != nil {
					t.Fatalf("Expected epoch nanoseconds, got: %s", output)
				}
				if epoch != 1757114490000000000 {
					t.Errorf("Expected 1757114490000000000, got %d", epoch)
				}
			},
		},
		{
			name: "invalid timestamp",
			args: []string{"invalid-timestamp"},
			validate: func(t *testing.T, output string, err error) {
				if err == nil {
					t.Error("Expected error for invalid timestamp")
				}
				if !strings.Contains(err.Error(), "could not parse input") {
					t.Errorf("Expected parsing error, got: %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := run(tt.args)
			tt.validate(t, output, err)
		})
	}
}

func TestTimestampToEpochString(t *testing.T) {
	tests := []struct {
		name      string
		timestamp string
		outputNs  bool
	}{
		{"basic timestamp seconds", "2025-08-31 12:34:56", false},
		{"basic timestamp nanoseconds", "2025-08-31 12:34:56", true},
		{"unix epoch", "1970-01-01 00:00:00", false},
		{"Y2K timestamp", "2000-01-01 00:00:00", false},
		{"ISO 8601 timestamp seconds", "2025-09-05T23:21:30Z", false},
		{"ISO 8601 timestamp nanoseconds", "2025-09-05T23:21:30Z", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := timestampToEpochString(tt.timestamp, tt.outputNs)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			epoch, parseErr := strconv.ParseInt(output, 10, 64)
			if parseErr != nil {
				t.Fatalf("Failed to parse epoch output: %v", parseErr)
			}

			// For ISO 8601 timestamps, we compare the original time value, not format
			if strings.Contains(tt.timestamp, "T") && strings.HasSuffix(tt.timestamp, "Z") {
				var expectedTime time.Time
				expectedTime, err = time.Parse(isoTimeFormat, tt.timestamp)
				if err != nil {
					t.Fatalf("Failed to parse expected time: %v", err)
				}

				var actualTime time.Time
				if tt.outputNs {
					actualTime = time.Unix(0, epoch)
				} else {
					actualTime = time.Unix(epoch, 0)
				}

				if !actualTime.Equal(expectedTime) {
					t.Errorf("Time mismatch: expected %v, got %v", expectedTime, actualTime)
				}
			} else {
				// Regular format - do string comparison
				var backToTimestamp string
				if tt.outputNs {
					backToTimestamp = time.Unix(0, epoch).Format(timeFormat)
				} else {
					backToTimestamp = time.Unix(epoch, 0).Format(timeFormat)
				}

				if backToTimestamp != tt.timestamp {
					t.Errorf("Round trip failed: expected %s, got %s", tt.timestamp, backToTimestamp)
				}
			}
		})
	}
}

func TestEpochToTimestampString(t *testing.T) {
	now := time.Now()
	epochSeconds := now.Unix()
	epochNanos := now.UnixNano()

	tests := []struct {
		name     string
		epoch    string
		inputNs  bool
		expected string
	}{
		{
			name:     "seconds to timestamp",
			epoch:    strconv.FormatInt(epochSeconds, 10),
			inputNs:  false,
			expected: time.Unix(epochSeconds, 0).Format(timeFormat),
		},
		{
			name:     "nanoseconds to timestamp",
			epoch:    strconv.FormatInt(epochNanos, 10),
			inputNs:  true,
			expected: time.Unix(0, epochNanos).Format(timeFormat),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := epochToTimestampString(tt.epoch, tt.inputNs)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if output != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, output)
			}
		})
	}
}

func TestParseNaturalLanguage(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(t *testing.T, result time.Time, err error)
	}{
		{
			name:  "7 days ago",
			input: "7 days ago",
			validate: func(t *testing.T, result time.Time, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				expected := time.Now().AddDate(0, 0, -7)
				if abs(result.Unix()-expected.Unix()) > 3600 {
					t.Errorf("Expected time around %v, got %v", expected, result)
				}
			},
		},
		{
			name:  "tomorrow",
			input: "tomorrow",
			validate: func(t *testing.T, result time.Time, err error) {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				// Should be within the next day
				now := time.Now()
				if result.Before(now) || result.After(now.AddDate(0, 0, 2)) {
					t.Errorf("Expected tomorrow, got %v", result)
				}
			},
		},
		{
			name:  "invalid natural language",
			input: "completely invalid nonsense string",
			validate: func(t *testing.T, result time.Time, err error) {
				if err == nil {
					t.Error("Expected error for invalid natural language")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseNaturalLanguage(tt.input)
			tt.validate(t, result, err)
		})
	}
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestErrorHandling(t *testing.T) {
	t.Run("invalid timestamp format", func(t *testing.T) {
		_, err := timestampToEpochString("invalid-format", false)
		if err == nil {
			t.Error("Expected error for invalid timestamp format")
		}
	})

	t.Run("invalid epoch format", func(t *testing.T) {
		_, err := epochToTimestampString("not-a-number", false)
		if err == nil {
			t.Error("Expected error for invalid epoch format")
		}
	})
}
