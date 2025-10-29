package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
)

type MLPredictResponse struct {
	Prediction string `json:"prediction"`
	ModelHash  string `json:"model_hash"`
}

type MLTrainResponse map[string]any

func mlServiceURL() string {
	url := os.Getenv("ML_SERVICE_URL")
	if url == "" {
		// nome único do serviço no docker-compose (abaixo)
		url = "http://ml-modelo-service:8005"
	}
	return url
}

func PostFilesToML(endpoint string, files []*multipart.FileHeader) (*http.Response, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			return nil, fmt.Errorf("open upload file: %w", err)
		}
		defer f.Close()

		part, err := writer.CreateFormFile("files", fh.Filename)
		if err != nil {
			return nil, fmt.Errorf("create form file: %w", err)
		}
		if _, err := io.Copy(part, f); err != nil {
			return nil, fmt.Errorf("copy file content: %w", err)
		}
	}
	writer.Close()

	req, err := http.NewRequest(http.MethodPost, mlServiceURL()+endpoint, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	return client.Do(req)
}

func CallMLPredict(files []*multipart.FileHeader) (*MLPredictResponse, error) {
	resp, err := PostFilesToML("/predict", files)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ml /predict error: status=%d body=%s", resp.StatusCode, string(b))
	}
	var out MLPredictResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode ml predict json: %w", err)
	}
	return &out, nil
}

func CallMLTrain(files []*multipart.FileHeader) (MLTrainResponse, error) {
	resp, err := PostFilesToML("/train", files)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ml /train error: status=%d body=%s", resp.StatusCode, string(b))
	}
	var out MLTrainResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode ml train json: %w", err)
	}
	return out, nil
}
