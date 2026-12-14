package media

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Store saves an upload under directory and returns the relative object path.
// With SUPABASE_URL + SUPABASE_SERVICE_KEY it uploads to a public Supabase Storage
// bucket; otherwise it uses the local "public" disk.
func Store(ctx context.Context, upload *web.Upload, directory string) (string, error) {
	if usingSupabase() {
		return storeSupabase(ctx, upload, directory)
	}

	return upload.Store(ctx, storage.Use("public"), directory)
}

// Delete removes a previously stored object.
func Delete(ctx context.Context, objectPath string) error {
	if objectPath == "" {
		return nil
	}
	if usingSupabase() {
		return deleteSupabase(ctx, objectPath)
	}

	return storage.Use("public").Delete(ctx, objectPath)
}

// URL returns a publicly reachable URL for the object path.
func URL(ctx context.Context, objectPath string) (string, error) {
	if objectPath == "" {
		return "", nil
	}
	if usingSupabase() {
		return supabasePublicURL(objectPath), nil
	}

	return storage.Use("public").URL(ctx, objectPath)
}

func usingSupabase() bool {
	return strings.TrimSpace(os.Getenv("SUPABASE_URL")) != "" &&
		strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_KEY")) != ""
}

func supabaseBucket() string {
	if bucket := strings.TrimSpace(os.Getenv("SUPABASE_STORAGE_BUCKET")); bucket != "" {
		return bucket
	}
	return "portfolio"
}

func supabaseBaseURL() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
}

func supabasePublicURL(objectPath string) string {
	return fmt.Sprintf("%s/storage/v1/object/public/%s/%s",
		supabaseBaseURL(),
		url.PathEscape(supabaseBucket()),
		escapeObjectPath(objectPath),
	)
}

func escapeObjectPath(objectPath string) string {
	parts := strings.Split(objectPath, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func randomName(ext string) (string, error) {
	var b [20]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := hex.EncodeToString(b[:])
	if ext != "" {
		return name + "." + strings.TrimPrefix(ext, "."), nil
	}
	return name, nil
}

func storeSupabase(ctx context.Context, upload *web.Upload, directory string) (string, error) {
	name, err := randomName(upload.Extension())
	if err != nil {
		return "", err
	}

	objectPath := path.Join(strings.Trim(directory, "/"), name)
	file, err := upload.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s",
		supabaseBaseURL(),
		url.PathEscape(supabaseBucket()),
		escapeObjectPath(objectPath),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, file)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("SUPABASE_SERVICE_KEY"))
	req.Header.Set("apikey", os.Getenv("SUPABASE_SERVICE_KEY"))
	if ctype := upload.ContentType(); ctype != "" {
		req.Header.Set("Content-Type", ctype)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	req.Header.Set("x-upsert", "true")

	client := &http.Client{Timeout: 60 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return "", fmt.Errorf("supabase storage upload failed (%d): %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	return objectPath, nil
}

func deleteSupabase(ctx context.Context, objectPath string) error {
	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s",
		supabaseBaseURL(),
		url.PathEscape(supabaseBucket()),
		escapeObjectPath(objectPath),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("SUPABASE_SERVICE_KEY"))
	req.Header.Set("apikey", os.Getenv("SUPABASE_SERVICE_KEY"))

	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 && res.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("supabase storage delete failed (%d): %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}
