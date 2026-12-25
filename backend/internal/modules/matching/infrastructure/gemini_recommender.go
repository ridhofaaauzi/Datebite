package infrastructure

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/datebite/backend/internal/modules/matching/domain"
)

// GeminiExtractor calls Google Gemini API to extract structured food constraints from Indonesian natural language.
type GeminiExtractor struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGeminiExtractor(apiKey, model string) *GeminiExtractor {
	if strings.TrimSpace(model) == "" {
		model = "gemini-2.0-flash"
	}
	return &GeminiExtractor{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: 6 * time.Second},
	}
}

func (g *GeminiExtractor) ExtractConstraints(ctx context.Context, prompt string) (*domain.AIConstraints, error) {
	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		g.model,
		g.apiKey,
	)

	systemPrompt := `Kamu adalah asisten ekstraksi preferensi makanan DateBite.
Ubah permintaan user bahasa Indonesia menjadi JSON valid dengan format persis ini (tanpa markdown):
{
  "maxSpice": null atau angka 0..3 (0=tidak pedas, 1=sedikit, 2=sedang, 3=pedas),
  "preferSpicy": boolean,
  "maxBudgetTier": null atau angka 1..4 (1=<50rb, 2=50-100rb, 3=100-200rb, 4=>200rb),
  "preferLight": boolean,
  "preferHeavy": boolean,
  "boostCategories": array string dari ["berkuah","bakar-goreng","nasi-mie","japanese-korean","western","seafood","cemilan-dessert"],
  "excludedKeywords": array string makanan yang tidak diinginkan,
  "labels": array string pendek bahasa Indonesia untuk badge UI
}`

	payload := map[string]any{
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]string{
					{"text": systemPrompt + "\n\nPermintaan user: " + prompt},
				},
			},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"temperature":      0.2,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini status %d", resp.StatusCode)
	}

	var apiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decode gemini response: %w", err)
	}
	if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty gemini candidates")
	}

	rawJSON := strings.TrimSpace(apiResp.Candidates[0].Content.Parts[0].Text)
	rawJSON = strings.TrimPrefix(rawJSON, "```json")
	rawJSON = strings.TrimPrefix(rawJSON, "```")
	rawJSON = strings.TrimSuffix(rawJSON, "```")
	rawJSON = strings.TrimSpace(rawJSON)

	var out domain.AIConstraints
	if err := json.Unmarshal([]byte(rawJSON), &out); err != nil {
		return nil, fmt.Errorf("parse gemini constraints json: %w", err)
	}
	return &out, nil
}
