package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// createTestImage creates a simple test PNG image
func createTestImage(width, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with a gradient pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.RGBA{
				R: uint8((x * 255) / width),
				G: uint8((y * 255) / height),
				B: 128,
				A: 255,
			}
			img.Set(x, y, c)
		}
	}

	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

// createMultipartRequest creates a multipart form-data request with a file
func createMultipartRequest(fieldName, fileName string, fileData []byte) (*http.Request, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		return nil, err
	}

	_, err = part.Write(fileData)
	if err != nil {
		return nil, err
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	req := httptest.NewRequest(http.MethodPost, "/compress", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	return req, nil
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	healthHandler(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	if !strings.Contains(string(body), "healthy") {
		t.Errorf("expected 'healthy' in response, got %s", string(body))
	}
}

func TestCompressHandler_Success(t *testing.T) {
	// Create a test PNG image
	testImage := createTestImage(100, 100)

	req, err := createMultipartRequest("upload", "test.png", testImage)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	compressHandler(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", resp.StatusCode, string(body))
	}

	// Verify JSON response structure
	var successResp SuccessResponse
	err = json.Unmarshal(body, &successResp)
	if err != nil {
		t.Errorf("failed to parse JSON response: %v", err)
	}

	// Verify base64 image data exists
	if successResp.Image == "" {
		t.Error("expected non-empty image data")
	}

	// Verify we can decode the base64 image
	_, err = base64.StdEncoding.DecodeString(successResp.Image)
	if err != nil {
		t.Errorf("failed to decode base64 image: %v", err)
	}

	// Verify content type
	if successResp.ContentType == "" {
		t.Error("expected non-empty content type")
	}

	// Verify size
	if successResp.Size <= 0 {
		t.Error("expected positive size")
	}
}

func TestCompressHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/compress", nil)
	w := httptest.NewRecorder()

	compressHandler(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", resp.StatusCode)
	}
}

func TestCompressHandler_NoFile(t *testing.T) {
	// Create a request without a file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/compress", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	compressHandler(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestCompressHandler_WrongFieldName(t *testing.T) {
	testImage := createTestImage(50, 50)

	// Use wrong field name (not "upload")
	req, err := createMultipartRequest("wrongfield", "test.png", testImage)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	compressHandler(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestCompressHandler_InvalidFileType(t *testing.T) {
	// Create a text file instead of an image
	invalidData := []byte("this is not an image")

	req, err := createMultipartRequest("upload", "test.txt", invalidData)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	compressHandler(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d, body: %s", resp.StatusCode, string(body))
	}

	var errorResp ErrorResponse
	json.Unmarshal(body, &errorResp)

	if !strings.Contains(errorResp.Error, "invalid file type") {
		t.Errorf("expected 'invalid file type' error, got: %s", errorResp.Error)
	}
}

func TestValidateFileMime(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected bool
	}{
		{
			name:     "valid PNG",
			data:     createTestImage(10, 10),
			expected: true,
		},
		{
			name:     "invalid text",
			data:     []byte("not an image"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateFileMime(tt.data)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestIsAcceptableSizeLimit(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected bool
	}{
		{
			name:     "small image",
			size:     1024 * 1024, // 1MB
			expected: true,
		},
		{
			name:     "exactly 6MB",
			size:     6 * 1024 * 1024,
			expected: true,
		},
		{
			name:     "over limit",
			size:     7 * 1024 * 1024,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAcceptableSizeLimit(tt.size)
			if result != tt.expected {
				t.Errorf("expected %v, got %v for size %d", tt.expected, result, tt.size)
			}
		})
	}
}

func TestCompressImage(t *testing.T) {
	// Create a test image
	testImage := createTestImage(100, 100)

	// Compress it
	compressed, err := compressImage(testImage)
	if err != nil {
		t.Fatalf("compression failed: %v", err)
	}

	if len(compressed) == 0 {
		t.Error("expected non-empty compressed data")
	}

	// Compressed image should ideally be smaller, but this depends on the image content
	t.Logf("Original size: %d bytes, Compressed size: %d bytes", len(testImage), len(compressed))
}

func TestWriteJSONError(t *testing.T) {
	w := httptest.NewRecorder()
	writeJSONError(w, "test error", http.StatusBadRequest)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}

	var errorResp ErrorResponse
	err := json.Unmarshal(body, &errorResp)
	if err != nil {
		t.Errorf("failed to parse JSON: %v", err)
	}

	if errorResp.Error != "test error" {
		t.Errorf("expected 'test error', got '%s'", errorResp.Error)
	}
}

func TestWriteJSONSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	testData := []byte("test image data")
	writeJSONSuccess(w, testData, "image/png")

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var successResp SuccessResponse
	err := json.Unmarshal(body, &successResp)
	if err != nil {
		t.Errorf("failed to parse JSON: %v", err)
	}

	if successResp.ContentType != "image/png" {
		t.Errorf("expected 'image/png', got '%s'", successResp.ContentType)
	}

	if successResp.Size != len(testData) {
		t.Errorf("expected size %d, got %d", len(testData), successResp.Size)
	}

	// Verify base64 encoding
	decoded, err := base64.StdEncoding.DecodeString(successResp.Image)
	if err != nil {
		t.Errorf("failed to decode base64: %v", err)
	}

	if !bytes.Equal(decoded, testData) {
		t.Error("decoded data does not match original")
	}
}
