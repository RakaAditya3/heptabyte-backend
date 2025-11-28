package utils

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"time"

	"novalux-backend/internal/config"
)

func UploadToSupabase(folder string, file multipart.File, header *multipart.FileHeader) (string, error) {
	buf := bytes.NewBuffer(nil)
	io.Copy(buf, file)

	fileExt := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), fileExt)

	storageURL := fmt.Sprintf("%s/storage/v1/object/%s/%s/%s",
		config.Cfg.SupabaseURL,
		config.Cfg.SupabaseBucket,
		folder,
		filename,
	)

	req, err := http.NewRequest("POST", storageURL, bytes.NewReader(buf.Bytes()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", header.Header.Get("Content-Type"))
	req.Header.Set("Authorization", "Bearer "+config.Cfg.SupabaseKey)
	req.Header.Set("apikey", config.Cfg.SupabaseKey)
	req.Header.Set("x-upsert", "true")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to upload: %s", string(body))
	}

	publicURL := fmt.Sprintf(
		"%s/storage/v1/object/public/%s/%s/%s",
		config.Cfg.SupabaseURL,
		config.Cfg.SupabaseBucket,
		folder,
		filename,
	)

	return publicURL, nil
}
