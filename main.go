package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// isChinese checks if a string contains any Chinese characters.
func isChinese(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// filterM3U filters M3U content based on Chinese characters and quality.
func filterM3U(inputPath string) ([]string, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	var filteredLines []string
	scanner := bufio.NewScanner(file)

	// Regex for quality filtering
	qualityRegex := regexp.MustCompile(`(720p|1080p|2160p)`)

	var nextLineIsLink bool
	var tempLine string // To store the #EXTINF line for quality check

	for scanner.Scan() {
		line := scanner.Text()

		if nextLineIsLink {
			// This is the link line, always add it if the previous #EXTINF line was kept
			filteredLines = append(filteredLines, tempLine) // Add the #EXTINF line first
			filteredLines = append(filteredLines, line)     // Then add the link line
			nextLineIsLink = false
			tempLine = ""
			continue
		}

		if strings.HasPrefix(line, "#EXTINF") {
			if isChinese(line) {
				// First filter: keep lines with Chinese characters
				tempLine = line
				nextLineIsLink = true
			}
		} else if strings.HasPrefix(line, "#EXTM3U") {
			// Always keep the M3U header
			filteredLines = append(filteredLines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading input file: %w", err)
	}

	// Second pass for quality filtering
	var finalFilteredLines []string
	var prevLine string // To store the #EXTINF line for link

	for _, line := range filteredLines {
		if strings.HasPrefix(line, "#EXTINF") {
			if qualityRegex.MatchString(line) {
				finalFilteredLines = append(finalFilteredLines, line)
				prevLine = line
			} else {
				prevLine = "" // Reset if quality not matched
			}
		} else if prevLine != "" {
			// This is the link line corresponding to a quality-matched #EXTINF
			finalFilteredLines = append(finalFilteredLines, line)
			prevLine = "" // Reset after adding the link
		} else if strings.HasPrefix(line, "#EXTM3U") {
			finalFilteredLines = append(finalFilteredLines, line)
		}
	}

	return finalFilteredLines, nil
}

func main() {
	m3uURLFlag := flag.String("m3u-url", "https://iptv-org.github.io/iptv/index.m3u", "URL of the M3U file to download")
	configFilePath := flag.String("config", "config.json", "Path to the WebDAV configuration JSON file")
	flag.Parse()

	m3uURL := *m3uURLFlag
	inputPath := "index.m3u"

	fmt.Printf("Downloading M3U file from %s to %s...\n", m3uURL, inputPath)
	err := downloadFile(m3uURL, inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error downloading M3U file: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("M3U file downloaded successfully.")

	filteredContent, err := filterM3U(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error filtering M3U: %v\n", err)
		os.Exit(1)
	}

	outputFile := "filtered.m3u"
	err = saveToFile(outputFile, filteredContent)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error saving filtered M3U to file: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Filtered M3U saved to %s\n", outputFile)

	// WebDAV synchronization
	var config WebDAVConfig

	// Try to load from config file specified by flag, or default config.json
	if _, err := os.Stat(*configFilePath); err == nil {
		loadedConfig, loadErr := loadConfig(*configFilePath)
		if loadErr != nil {
			fmt.Fprintf(os.Stderr, "Error loading config from %s: %v\n", *configFilePath, loadErr)
			// Continue, try environment variables
		} else {
			config = loadedConfig
		}
	} else {
		fmt.Printf("Config file %s not found, checking environment variables for WebDAV credentials.\n", *configFilePath)
	}

	// Environment variables override config file
	if os.Getenv("WEBDAV_URL") != "" {
		config.URL = os.Getenv("WEBDAV_URL")
	}
	if os.Getenv("WEBDAV_USER") != "" {
		config.Username = os.Getenv("WEBDAV_USER")
	}
	if os.Getenv("WEBDAV_PASS") != "" {
		config.Password = os.Getenv("WEBDAV_PASS")
	}

	if config.URL == "" || config.Username == "" || config.Password == "" {
		fmt.Println("WebDAV credentials not provided (neither via environment variables nor config file). Skipping WebDAV sync.")
	} else {
		err = syncToWebDAV(config.URL, config.Username, config.Password, outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error syncing to WebDAV: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Filtered M3U synced to WebDAV at %s\n", config.URL)
	}
}

// WebDAVConfig holds the configuration for WebDAV synchronization.
type WebDAVConfig struct {
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// loadConfig loads WebDAV configuration from a JSON file.
func loadConfig(filepath string) (WebDAVConfig, error) {
	var config WebDAVConfig
	configFile, err := os.Open(filepath)
	if err != nil {
		return config, fmt.Errorf("failed to open config file: %w", err)
	}
	defer configFile.Close()

	decoder := json.NewDecoder(configFile)
	if err := decoder.Decode(&config); err != nil {
		return config, fmt.Errorf("failed to decode config file: %w", err)
	}
	return config, nil
}

// saveToFile writes the given lines to a file.
func saveToFile(outputPath string, lines []string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, line := range lines {
		_, err := writer.WriteString(line + "\n")
		if err != nil {
			return fmt.Errorf("failed to write line to file: %w", err)
		}
	}
	return writer.Flush()
}

// downloadFile downloads a file from a given URL to a local path.
func downloadFile(url, filepath string) error {
	client := http.Client{
		Timeout: 30 * time.Second, // Set a timeout for the download
	}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write downloaded data to file: %w", err)
	}

	return nil
}

// syncToWebDAV uploads a file to a WebDAV server.
func syncToWebDAV(url, username, password, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file for WebDAV sync: %w", err)
	}
	defer file.Close()

	req, err := http.NewRequest(http.MethodPut, url, file)
	if err != nil {
		return fmt.Errorf("failed to create WebDAV request: %w", err)
	}
	req.SetBasicAuth(username, password)
	req.Header.Set("Content-Type", "application/x-mpegURL") // M3U file type

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute WebDAV request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("WebDAV sync failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}
