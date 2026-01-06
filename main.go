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

// indexHandler serves the HTML web interface
func indexHandler(w http.ResponseWriter, r *http.Request) {
	// Only serve index on root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(htmlTemplate))
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Image Compressor</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }

        .container {
            max-width: 800px;
            margin: 0 auto;
            background: white;
            border-radius: 12px;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
            overflow: hidden;
        }

        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            text-align: center;
        }

        .header h1 {
            font-size: 2.5em;
            margin-bottom: 10px;
        }

        .header p {
            font-size: 1.1em;
            opacity: 0.9;
        }

        .content {
            padding: 40px;
        }

        .upload-area {
            border: 3px dashed #667eea;
            border-radius: 8px;
            padding: 40px;
            text-align: center;
            cursor: pointer;
            transition: all 0.3s ease;
            background: #f8f9fa;
        }

        .upload-area:hover {
            border-color: #764ba2;
            background: #f0f0f0;
        }

        .upload-area.dragover {
            border-color: #764ba2;
            background: #e8e8ff;
        }

        .upload-icon {
            font-size: 4em;
            margin-bottom: 20px;
        }

        .upload-text {
            font-size: 1.2em;
            color: #666;
            margin-bottom: 10px;
        }

        .file-input {
            display: none;
        }

        .btn {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            padding: 12px 30px;
            font-size: 1em;
            border-radius: 6px;
            cursor: pointer;
            transition: transform 0.2s ease;
            display: inline-block;
            margin-top: 10px;
        }

        .btn:hover {
            transform: translateY(-2px);
        }

        .btn:disabled {
            opacity: 0.5;
            cursor: not-allowed;
            transform: none;
        }

        .preview-area {
            margin-top: 30px;
            display: none;
        }

        .preview-grid {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-top: 20px;
        }

        .preview-box {
            border: 1px solid #ddd;
            border-radius: 8px;
            padding: 15px;
            background: #f8f9fa;
        }

        .preview-box h3 {
            margin-bottom: 10px;
            color: #667eea;
        }

        .preview-box img {
            max-width: 100%;
            border-radius: 4px;
            margin-bottom: 10px;
        }

        .stats {
            font-size: 0.9em;
            color: #666;
        }

        .stats-item {
            margin: 5px 0;
        }

        .savings {
            color: #28a745;
            font-weight: bold;
        }

        .error {
            background: #f8d7da;
            color: #721c24;
            padding: 15px;
            border-radius: 6px;
            margin-top: 20px;
            display: none;
        }

        .success {
            background: #d4edda;
            color: #155724;
            padding: 15px;
            border-radius: 6px;
            margin-top: 20px;
            display: none;
        }

        .loading {
            display: none;
            text-align: center;
            margin-top: 20px;
        }

        .spinner {
            border: 4px solid #f3f3f3;
            border-top: 4px solid #667eea;
            border-radius: 50%;
            width: 40px;
            height: 40px;
            animation: spin 1s linear infinite;
            margin: 0 auto;
        }

        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }

        .download-btn {
            margin-top: 10px;
        }

        @media (max-width: 768px) {
            .preview-grid {
                grid-template-columns: 1fr;
            }

            .header h1 {
                font-size: 2em;
            }

            .content {
                padding: 20px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🖼️ Image Compressor</h1>
            <p>Compress PNG and JPEG images with libvips</p>
        </div>

        <div class="content">
            <div class="upload-area" id="uploadArea">
                <div class="upload-icon">📁</div>
                <div class="upload-text">Click to upload or drag and drop</div>
                <div style="color: #999; font-size: 0.9em;">PNG or JPEG (max 10MB)</div>
                <input type="file" id="fileInput" class="file-input" accept="image/png,image/jpeg">
            </div>

            <div class="loading" id="loading">
                <div class="spinner"></div>
                <p style="margin-top: 10px;">Compressing image...</p>
            </div>

            <div class="error" id="error"></div>
            <div class="success" id="success"></div>

            <div class="preview-area" id="previewArea">
                <h2 style="margin-bottom: 20px;">Results</h2>
                <div class="preview-grid">
                    <div class="preview-box">
                        <h3>Original Image</h3>
                        <img id="originalImg" alt="Original">
                        <div class="stats">
                            <div class="stats-item">Size: <span id="originalSize">-</span></div>
                            <div class="stats-item">Type: <span id="originalType">-</span></div>
                        </div>
                    </div>
                    <div class="preview-box">
                        <h3>Compressed Image</h3>
                        <img id="compressedImg" alt="Compressed">
                        <div class="stats">
                            <div class="stats-item">Size: <span id="compressedSize">-</span></div>
                            <div class="stats-item">Type: <span id="compressedType">-</span></div>
                            <div class="stats-item savings">Saved: <span id="savings">-</span></div>
                        </div>
                        <button class="btn download-btn" id="downloadBtn">Download Compressed Image</button>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        const uploadArea = document.getElementById('uploadArea');
        const fileInput = document.getElementById('fileInput');
        const loading = document.getElementById('loading');
        const error = document.getElementById('error');
        const success = document.getElementById('success');
        const previewArea = document.getElementById('previewArea');
        const originalImg = document.getElementById('originalImg');
        const compressedImg = document.getElementById('compressedImg');
        const downloadBtn = document.getElementById('downloadBtn');

        let compressedBlob = null;
        let originalFileName = '';

        // Click to upload
        uploadArea.addEventListener('click', () => fileInput.click());

        // File input change
        fileInput.addEventListener('change', (e) => {
            if (e.target.files.length > 0) {
                handleFile(e.target.files[0]);
            }
        });

        // Drag and drop
        uploadArea.addEventListener('dragover', (e) => {
            e.preventDefault();
            uploadArea.classList.add('dragover');
        });

        uploadArea.addEventListener('dragleave', () => {
            uploadArea.classList.remove('dragover');
        });

        uploadArea.addEventListener('drop', (e) => {
            e.preventDefault();
            uploadArea.classList.remove('dragover');
            if (e.dataTransfer.files.length > 0) {
                handleFile(e.dataTransfer.files[0]);
            }
        });

        function formatBytes(bytes) {
            if (bytes === 0) return '0 Bytes';
            const k = 1024;
            const sizes = ['Bytes', 'KB', 'MB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
        }

        function showError(message) {
            error.textContent = message;
            error.style.display = 'block';
            success.style.display = 'none';
            setTimeout(() => {
                error.style.display = 'none';
            }, 5000);
        }

        function showSuccess(message) {
            success.textContent = message;
            success.style.display = 'block';
            error.style.display = 'none';
            setTimeout(() => {
                success.style.display = 'none';
            }, 5000);
        }

        async function handleFile(file) {
            // Validate file
            if (!file.type.match(/image\/(png|jpeg)/)) {
                showError('Please select a PNG or JPEG image');
                return;
            }

            if (file.size > 10 * 1024 * 1024) {
                showError('File size must be less than 10MB');
                return;
            }

            originalFileName = file.name;

            // Show loading
            loading.style.display = 'block';
            previewArea.style.display = 'none';
            error.style.display = 'none';
            success.style.display = 'none';

            // Show original image
            const originalUrl = URL.createObjectURL(file);
            originalImg.src = originalUrl;
            document.getElementById('originalSize').textContent = formatBytes(file.size);
            document.getElementById('originalType').textContent = file.type;

            try {
                // Create form data
                const formData = new FormData();
                formData.append('upload', file);

                // Upload and compress
                const response = await fetch('/compress', {
                    method: 'POST',
                    body: formData
                });

                if (!response.ok) {
                    const errorData = await response.json();
                    throw new Error(errorData.error || 'Compression failed');
                }

                const data = await response.json();

                // Decode base64 image
                const binaryString = atob(data.image);
                const bytes = new Uint8Array(binaryString.length);
                for (let i = 0; i < binaryString.length; i++) {
                    bytes[i] = binaryString.charCodeAt(i);
                }
                compressedBlob = new Blob([bytes], { type: data.content_type });

                // Show compressed image
                const compressedUrl = URL.createObjectURL(compressedBlob);
                compressedImg.src = compressedUrl;
                document.getElementById('compressedSize').textContent = formatBytes(data.size);
                document.getElementById('compressedType').textContent = data.content_type;

                // Calculate savings
                const savings = ((1 - data.size / file.size) * 100).toFixed(1);
                document.getElementById('savings').textContent = savings + '% (' + formatBytes(file.size - data.size) + ')';

                // Show preview
                loading.style.display = 'none';
                previewArea.style.display = 'block';
                showSuccess('Image compressed successfully!');

            } catch (err) {
                loading.style.display = 'none';
                showError('Error: ' + err.message);
            }
        }

        // Download button
        downloadBtn.addEventListener('click', () => {
            if (!compressedBlob) return;

            const url = URL.createObjectURL(compressedBlob);
            const a = document.createElement('a');
            a.href = url;
            a.download = 'compressed-' + originalFileName;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            URL.revokeObjectURL(url);

            showSuccess('Download started!');
        });
    </script>
</body>
</html>`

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
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/compress", compressHandler)
	http.HandleFunc("/health", healthHandler)

	// Start the server
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0"
	}
	addr := fmt.Sprintf("%s:%s", host, port)
	log.Printf("Image compression service starting on port %s", port)
	log.Printf("Endpoints:")
	log.Printf("  GET  /         - web interface")
	log.Printf("  POST /compress - compress images (multipart/form-data with 'upload' field)")
	log.Printf("  GET  /health   - health check")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
