package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/h2non/bimg"
)

const MAX_IMAGE_SIZE = 10 * 1024 * 1024 // 10MB max upload size
const MAX_RETURN_SIZE = 6               // in mb
const NUM_OF_BYTES_IN_MB = 1048576.0

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a successful compression response
type SuccessResponse struct {
	Image       string `json:"image"`        // base64 encoded image
	ContentType string `json:"content_type"` // mime type of compressed image
	Size        int    `json:"size"`         // size in bytes
}

// Returns boolean based on newly compressed size to determine if response will be successful
func isAcceptableSizeLimit(imageSize int) bool {
	return (float64(imageSize) / NUM_OF_BYTES_IN_MB) <= MAX_RETURN_SIZE
}

func compressImage(buffer []byte) ([]byte, error) {
	processed, err := bimg.NewImage(buffer).Process(bimg.Options{
		StripMetadata: true,
		Palette:       true,
	})
	if err != nil {
		return nil, err
	}

	return processed, nil
}

func validateFileMime(buffer []byte) bool {
	acceptedMimeTypes := []string{"image/png", "image/jpeg"}

	mime := http.DetectContentType(buffer)

	for _, mimeType := range acceptedMimeTypes {
		if mimeType == mime {
			return true
		}
	}

	return false
}

// writeJSONError writes an error response as JSON
func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

// writeJSONSuccess writes a success response as JSON
func writeJSONSuccess(w http.ResponseWriter, imageData []byte, contentType string) {
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	response := SuccessResponse{
		Image:       imageBase64,
		ContentType: contentType,
		Size:        len(imageData),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// compressHandler handles image compression requests
func compressHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form with max memory of 10MB
	err := r.ParseMultipartForm(MAX_IMAGE_SIZE)
	if err != nil {
		log.Printf("failed to parse multipart form: %v", err)
		writeJSONError(w, "failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get the uploaded file
	file, header, err := r.FormFile("upload")
	if err != nil {
		log.Printf("failed to get uploaded file: %v", err)
		writeJSONError(w, "no file uploaded with key 'upload'", http.StatusBadRequest)
		return
	}
	defer file.Close()

	log.Printf("received file: %s, size: %d bytes", header.Filename, header.Size)

	// Read the file data
	fileData, err := io.ReadAll(file)
	if err != nil {
		log.Printf("failed to read file: %v", err)
		writeJSONError(w, "failed to read uploaded file", http.StatusInternalServerError)
		return
	}

	// Validate file MIME type
	if !validateFileMime(fileData) {
		log.Println("upload is invalid type")
		writeJSONError(w, "invalid file type, only PNG and JPEG are supported", http.StatusBadRequest)
		return
	}

	// Compress the image
	imageData, err := compressImage(fileData)
	if err != nil {
		log.Printf("failed to compress image: %v", err)
		writeJSONError(w, "failed to compress image", http.StatusInternalServerError)
		return
	}

	// Check size limit
	if !isAcceptableSizeLimit(len(imageData)) {
		log.Println("compressed image exceeds 6mb")
		writeJSONError(w, "compressed image exceeds 6MB size limit", http.StatusRequestEntityTooLarge)
		return
	}

	contentType := http.DetectContentType(imageData)
	log.Printf("image compressed successfully, original: %d bytes, compressed: %d bytes", header.Size, len(imageData))

	writeJSONSuccess(w, imageData, contentType)
}

// healthHandler handles health check requests
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func main() {
	// Set LD_LIBRARY_PATH for libvips
	currentDir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	if err != nil {
		log.Fatalf("failed to retrieve file path: %v", err)
	}
	os.Setenv("LD_LIBRARY_PATH", currentDir)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Set up HTTP handlers
	http.HandleFunc("/compress", compressHandler)
	http.HandleFunc("/health", healthHandler)

	// Start the server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Image compression service starting on port %s", port)
	log.Printf("Endpoints:")
	log.Printf("  POST /compress - compress images (multipart/form-data with 'upload' field)")
	log.Printf("  GET  /health   - health check")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
