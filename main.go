package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"
)

const timeFormat = "2006-01-02 15:04:05"
const isoTimeFormat = "2006-01-02T15:04:05Z"

func getHelpText() string {
	return `tcon - Timestamp conversion utility

Usage:
  tcon                        # Get current time as epoch seconds
  tcon ns                     # Get current time as epoch nanoseconds
  tcon <timestamp>            # Convert timestamp to epoch seconds
  tcon <timestamp> ns         # Convert timestamp to epoch nanoseconds
  tcon <epoch_seconds>        # Convert epoch seconds to timestamp
  tcon <epoch_nanoseconds> ns # Convert epoch nanoseconds to timestamp
  tcon <natural_language>     # Convert natural language to epoch seconds
  tcon <natural_language> ns  # Convert natural language to epoch nanoseconds

Examples:
  tcon                        # → 1725485725 (current time)
  tcon ns                     # → 1725485725123456789 (current time)
  tcon "2025-08-31 12:34:56"    # → 1756668896
  tcon "2025-08-31 12:34:56" ns # → 1756668896000000000
  tcon 1756668896             # → 2025-08-31 12:34:56
  tcon 1756668896000000000 ns # → 2025-08-31 12:34:56
  tcon "7 days ago"           # → 1724880925 (natural language)
  tcon "next Friday"          # → 1725580800 (natural language)
  tcon "tomorrow at 3pm"      # → 1725573600 (natural language)
  tcon "in 2 hours" ns        # → 1725493125000000000 (natural language)

Natural Language Support:
  - Relative times: "7 days ago", "in 2 hours", "next week"
  - Day references: "tomorrow", "yesterday", "next Friday"
  - Time specifications: "at 3pm", "at noon", "tonight at 11:30"
  - Combined expressions: "tomorrow at 3pm", "next Friday at 5:30pm"

Options:
  -h, --help    Show this help message
  help          Show this help message`
}

func showHelp() {
	fmt.Println(getHelpText())
}

func run(args []string) (string, error) {
	if len(args) == 0 {
		now := time.Now()
		return strconv.FormatInt(now.Unix(), 10), nil
	}

	input := args[0]

	if input == "-h" || input == "--help" || input == "help" {
		return getHelpText(), nil
	}

	if input == "ns" {
		now := time.Now()
		return strconv.FormatInt(now.UnixNano(), 10), nil
	}

	var outputNs bool
	if len(args) > 1 && args[1] == "ns" {
		outputNs = true
	}

	// Check if it's a timestamp format first
	if strings.Contains(input, "-") && strings.Contains(input, ":") {
		return timestampToEpochString(input, outputNs)
	}

	// Try parsing as epoch number
	if _, err := strconv.ParseInt(input, 10, 64); err == nil {
		return epochToTimestampString(input, outputNs)
	}

	// Finally try natural language parsing
	if parsedTime, err := parseNaturalLanguage(input); err == nil {
		if outputNs {
			return strconv.FormatInt(parsedTime.UnixNano(), 10), nil
		} else {
			return strconv.FormatInt(parsedTime.Unix(), 10), nil
		}
	}

	return "", fmt.Errorf("could not parse input: %s", input)
}

func parseNaturalLanguage(input string) (time.Time, error) {
	w := when.New(nil)
	w.Add(en.All...)
	w.Add(common.All...)

	result, err := w.Parse(input, time.Now())
	if err != nil {
		return time.Time{}, err
	}

	if result == nil {
		return time.Time{}, fmt.Errorf("could not parse natural language date")
	}

	return result.Time, nil
}

func main() {
	output, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(output)
}

func timestampToEpochString(timestamp string, outputNs bool) (string, error) {
	var t time.Time
	var err error

	// Try ISO 8601 format first
	if strings.Contains(timestamp, "T") && strings.HasSuffix(timestamp, "Z") {
		t, err = time.Parse(isoTimeFormat, timestamp)
	} else {
		t, err = time.ParseInLocation(timeFormat, timestamp, time.Local)
	}

	if err != nil {
		return "", fmt.Errorf("error parsing timestamp: %v", err)
	}

	if outputNs {
		return strconv.FormatInt(t.UnixNano(), 10), nil
	} else {
		return strconv.FormatInt(t.Unix(), 10), nil
	}
}

func timestampToEpoch(timestamp string, outputNs bool) {
	result, err := timestampToEpochString(timestamp, outputNs)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(result)
}

func epochToTimestampString(epochStr string, inputNs bool) (string, error) {
	epoch, err := strconv.ParseInt(epochStr, 10, 64)
	if err != nil {
		return "", fmt.Errorf("error parsing epoch: %v", err)
	}

	var t time.Time
	if inputNs {
		t = time.Unix(0, epoch)
	} else {
		t = time.Unix(epoch, 0)
	}

	return t.Format(timeFormat), nil
}

func epochToTimestamp(epochStr string, inputNs bool) {
	result, err := epochToTimestampString(epochStr, inputNs)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(result)
}
