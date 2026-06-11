package profile

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
)

// TrafficProfile defines malleable HTTP traffic characteristics
type TrafficProfile struct {
	UserAgent       string
	AcceptHeader    string
	AcceptLanguage  string
	AcceptEncoding  string
	Referer         string
	CustomHeaders   map[string]string
	MetadataHeader  string // Header to use for encoded metadata (e.g., "Cookie", "X-Requested-With")
}

// DefaultProfile returns a profile that mimics standard browser traffic
func DefaultProfile() *TrafficProfile {
	return &TrafficProfile{
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		AcceptHeader:   "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8",
		AcceptLanguage: "en-US,en;q=0.9",
		AcceptEncoding: "gzip, deflate, br",
		Referer:        "",
		CustomHeaders:  make(map[string]string),
		MetadataHeader: "Cookie",
	}
}

// ApacheProfile returns a profile that mimics Apache HTTP client
func ApacheProfile() *TrafficProfile {
	return &TrafficProfile{
		UserAgent:      "Apache-HttpClient/4.5.14 (Java/11.0.16)",
		AcceptHeader:   "*/*",
		AcceptLanguage: "",
		AcceptEncoding: "gzip,deflate",
		Referer:        "",
		CustomHeaders:  make(map[string]string),
		MetadataHeader: "X-Requested-With",
	}
}

// ApplyToRequest applies the traffic profile to an HTTP request
func (p *TrafficProfile) ApplyToRequest(req *http.Request) {
	if p.UserAgent != "" {
		req.Header.Set("User-Agent", p.UserAgent)
	}
	if p.AcceptHeader != "" {
		req.Header.Set("Accept", p.AcceptHeader)
	}
	if p.AcceptLanguage != "" {
		req.Header.Set("Accept-Language", p.AcceptLanguage)
	}
	if p.AcceptEncoding != "" {
		req.Header.Set("Accept-Encoding", p.AcceptEncoding)
	}
	if p.Referer != "" {
		req.Header.Set("Referer", p.Referer)
	}

	// Apply custom headers
	for key, value := range p.CustomHeaders {
		req.Header.Set(key, value)
	}
}

// EncodeMetadata encodes metadata into a header value using base64
func (p *TrafficProfile) EncodeMetadata(metadata string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(metadata))
	
	// Format based on header type
	switch strings.ToLower(p.MetadataHeader) {
	case "cookie":
		// Format as cookie: session=<encoded_data>
		return fmt.Sprintf("session=%s", encoded)
	case "x-requested-with":
		// Format as custom header value
		return encoded
	default:
		return encoded
	}
}

// DecodeMetadata decodes base64-encoded metadata from a header value
func (p *TrafficProfile) DecodeMetadata(headerValue string) (string, error) {
	var encoded string
	
	// Extract encoded data based on header type
	switch strings.ToLower(p.MetadataHeader) {
	case "cookie":
		// Extract from cookie format: session=<encoded_data>
		parts := strings.Split(headerValue, "=")
		if len(parts) >= 2 {
			encoded = parts[1]
		} else {
			encoded = headerValue
		}
	default:
		encoded = headerValue
	}
	
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("failed to decode metadata: %w", err)
	}
	
	return string(decoded), nil
}

// AddMetadataToRequest adds encoded metadata to the request using the configured header
func (p *TrafficProfile) AddMetadataToRequest(req *http.Request, metadata string) {
	encodedValue := p.EncodeMetadata(metadata)
	req.Header.Set(p.MetadataHeader, encodedValue)
}
