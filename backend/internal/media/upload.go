package media

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/image/draw"
)

const MaxUploadBytes = 5 << 20 // 5 MB
const MaxDimension = 1600

func SaveUploadedImage(r io.Reader, uploadDir string) (string, error) {
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir upload dir: %w", err)
	}

	limited := io.LimitReader(r, MaxUploadBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read upload: %w", err)
	}
	if len(raw) == 0 {
		return "", errors.New("file kosong")
	}
	if len(raw) > MaxUploadBytes {
		return "", errors.New("ukuran file melebihi batas 5 MB")
	}

	mime := http.DetectContentType(raw)
	switch mime {
	case "image/webp":
		filename := uuid.NewString() + ".webp"
		outPath := filepath.Join(uploadDir, filename)
		if err := os.WriteFile(outPath, raw, 0o644); err != nil {
			return "", err
		}
		return "/uploads/" + filename, nil
	case "image/jpeg", "image/png":
		// decode, resize, and re-encode (strips metadata & ensures valid image)
		var img image.Image
		if mime == "image/jpeg" {
			img, err = jpeg.Decode(bytes.NewReader(raw))
		} else {
			img, err = png.Decode(bytes.NewReader(raw))
		}
		if err != nil {
			return "", errors.New("file gambar rusak atau tidak valid")
		}
		img = resizeIfNeeded(img, MaxDimension)

		id := uuid.NewString()
		ext := ".jpg"
		if mime == "image/png" {
			ext = ".png"
		}
		tmpPath := filepath.Join(uploadDir, id+ext)
		f, err := os.Create(tmpPath)
		if err != nil {
			return "", err
		}
		if mime == "image/png" {
			err = png.Encode(f, img)
		} else {
			err = jpeg.Encode(f, img, &jpeg.Options{Quality: 85})
		}
		closeErr := f.Close()
		if err != nil {
			_ = os.Remove(tmpPath)
			return "", err
		}
		if closeErr != nil {
			_ = os.Remove(tmpPath)
			return "", closeErr
		}

		// Convert to WebP automatically if cwebp is installed (enabled in Docker image)
		if cwebpBin, lookErr := exec.LookPath("cwebp"); lookErr == nil {
			webpPath := filepath.Join(uploadDir, id+".webp")
			cmd := exec.Command(cwebpBin, "-q", "84", tmpPath, "-o", webpPath)
			if runErr := cmd.Run(); runErr == nil {
				_ = os.Remove(tmpPath)
				return "/uploads/" + id + ".webp", nil
			}
		}

		return "/uploads/" + id + ext, nil
	default:
		return "", fmt.Errorf("format tidak didukung (%s). Gunakan JPEG, PNG, atau WebP", mime)
	}
}

func resizeIfNeeded(src image.Image, maxDim int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxDim && h <= maxDim {
		return src
	}
	var nw, nh int
	if w >= h {
		nw = maxDim
		nh = int(float64(h) * (float64(maxDim) / float64(w)))
	} else {
		nh = maxDim
		nw = int(float64(w) * (float64(maxDim) / float64(h)))
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	return dst
}

func IsValidImageURL(u string) bool {
	u = strings.TrimSpace(u)
	return u == "" || strings.HasPrefix(u, "/uploads/") || strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://")
}
