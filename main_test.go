package main

import (
	"os"
	"reflect"
	"testing"
)

func TestIsChinese(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"Contains Chinese", "你好世界", true},
		{"No Chinese", "Hello World", false},
		{"Mixed", "Hello 世界", true},
		{"Empty", "", false},
		{"Numbers", "12345", false},
		{"Symbols", "!@#$%", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isChinese(tt.s); got != tt.want {
				t.Errorf("isChinese() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterM3U(t *testing.T) {
	// Create a dummy M3U file for testing
	dummyM3UContent := []string{
		"#EXTM3U",
		`#EXTINF:-1 tvg-id="CCTV1.cn" tvg-name="CCTV1" tvg-logo="https://example.com/cctv1.png" group-title="央视",CCTV1 综合 1080p`,
		"http://example.com/cctv1_1080p.m3u8",
		`#EXTINF:-1 tvg-id="HBO.us" tvg-name="HBO" tvg-logo="https://example.com/hbo.png" group-title="Movies",HBO Movies 720p`,
		"http://example.com/hbo_720p.m3u8",
		`#EXTINF:-1 tvg-id="LocalChannel.cn" tvg-name="本地频道" group-title="地方台",本地频道 2160p`,
		"http://example.com/local_2160p.m3u8",
		`#EXTINF:-1 tvg-id="NonChinese.us" tvg-name="NonChinese" group-title="Other",NonChinese Channel`,
		"http://example.com/nonchinese.m3u8",
		`#EXTINF:-1 tvg-id="CCTV2.cn" tvg-name="CCTV2" group-title="央视",CCTV2 财经 720p`,
		"http://example.com/cctv2_720p.m3u8",
		`#EXTINF:-1 tvg-id="CCTV3.cn" tvg-name="CCTV3" group-title="央视",CCTV3 综艺`,
		"http://example.com/cctv3.m3u8",
	}

	inputPath := "test_input.m3u"
	err := saveToFile(inputPath, dummyM3UContent)
	if err != nil {
		t.Fatalf("Failed to create dummy M3U file: %v", err)
	}
	defer os.Remove(inputPath)

	expectedFilteredContent := []string{
		"#EXTM3U",
		`#EXTINF:-1 tvg-id="CCTV1.cn" tvg-name="CCTV1" tvg-logo="https://example.com/cctv1.png" group-title="央视",CCTV1 综合 1080p`,
		"http://example.com/cctv1_1080p.m3u8",
		`#EXTINF:-1 tvg-id="LocalChannel.cn" tvg-name="本地频道" group-title="地方台",本地频道 2160p`,
		"http://example.com/local_2160p.m3u8",
		`#EXTINF:-1 tvg-id="CCTV2.cn" tvg-name="CCTV2" group-title="央视",CCTV2 财经 720p`,
		"http://example.com/cctv2_720p.m3u8",
	}

	filtered, err := filterM3U(inputPath)
	if err != nil {
		t.Fatalf("filterM3U returned an error: %v", err)
	}

	if !reflect.DeepEqual(filtered, expectedFilteredContent) {
		t.Errorf("filterM3U() got = %v, want %v", filtered, expectedFilteredContent)
	}
}

// Mock saveToFile for testing purposes if needed, or use the actual one.
// For TestFilterM3U, we use the actual saveToFile to create the dummy input.
