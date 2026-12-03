package handler

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const maxUploadSize = 10 << 20 // 10 MB

var forbiddenPrefixes = [][]byte{
	[]byte("MZ"),
	[]byte("\x7fELF"),
	[]byte("#!"),
	[]byte("<?php"),
	[]byte("<script"),
	[]byte("<svg"),
	[]byte("PK\x03\x04"),
}

// SaveSecureWebP validates magic bytes, MIME type, decodes the image, and converts it to WebP.
func SaveSecureWebP(fh *multipart.FileHeader, destDir string) (string, error) {
	if fh.Size > maxUploadSize {
		return "", errors.New("image exceeds 10MB limit")
	}

	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxUploadSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxUploadSize {
		return "", errors.New("image exceeds 10MB limit")
	}

	trimmed := bytes.TrimSpace(data)
	lowerHead := bytes.ToLower(trimmed)
	for _, sig := range forbiddenPrefixes {
		if bytes.HasPrefix(lowerHead, bytes.ToLower(sig)) {
			return "", errors.New("malicious or unsupported file signature")
		}
	}

	mimeType := http.DetectContentType(data)
	switch mimeType {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
	default:
		return "", fmt.Errorf("unsupported image type: %s", mimeType)
	}

	// For JPEG/PNG/GIF, verify full image structure via image.Decode
	if mimeType != "image/webp" {
		if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
			return "", errors.New("corrupted or invalid image data")
		}
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", err
	}

	rnd := make([]byte, 12)
	_, _ = rand.Read(rnd)
	baseName := hex.EncodeToString(rnd)
	webpPath := filepath.Join(destDir, baseName+".webp")

	if mimeType == "image/webp" {
		if err := os.WriteFile(webpPath, data, 0644); err != nil {
			return "", err
		}
		return "/assets/images/crystals/" + baseName + ".webp", nil
	}

	tmpFile, err := os.CreateTemp("", "ishadam-upload-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	_, _ = tmpFile.Write(data)
	_ = tmpFile.Close()
	defer os.Remove(tmpPath)

	// Convert to WebP using cwebp or python3 PIL
	if err := exec.Command("cwebp", "-q", "85", tmpPath, "-o", webpPath).Run(); err != nil {
		pyCmd := fmt.Sprintf("from PIL import Image; Image.open(%q).save(%q, 'WEBP', quality=85)", tmpPath, webpPath)
		if err2 := exec.Command("python3", "-c", pyCmd).Run(); err2 != nil {
			// Fallback: save with verified extension if neither cwebp nor python3 PIL is installed
			ext := ".png"
			if strings.Contains(mimeType, "jpeg") {
				ext = ".jpg"
			}
			fallbackPath := filepath.Join(destDir, baseName+ext)
			if err3 := os.WriteFile(fallbackPath, data, 0644); err3 != nil {
				return "", err3
			}
			return "/assets/images/crystals/" + baseName + ext, nil
		}
	}

	return "/assets/images/crystals/" + baseName + ".webp", nil
}
