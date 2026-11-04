package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"euromillones/internal/validators"
)

var ErrSyncInProgress = errors.New("ya hay una sincronización en curso")

type SyncResult struct {
	Added int    `json:"added"`
	From  string `json:"from"`
	To    string `json:"to"`
}

type SyncService struct {
	draws   *DrawService
	apiKey  string
	baseURL string
	client  *http.Client
	mu      sync.Mutex
}

type remoteDraw struct {
	DrawDate    string `json:"drawDate"`
	Status      string `json:"status"`
	Combination []int  `json:"combination"`
	ResultData  struct {
		Stars []int `json:"estrellas"`
	} `json:"resultData"`
}

type rangeResponse struct {
	Data []remoteDraw `json:"data"`
	Meta struct {
		HasNext bool `json:"hasNext"`
	} `json:"meta"`
}

func NewSyncService(draws *DrawService, apiKey string, baseURL string) *SyncService {
	return &SyncService{
		draws: draws, apiKey: strings.TrimSpace(apiKey), baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *SyncService) Sync() (SyncResult, error) {
	if !s.mu.TryLock() {
		return SyncResult{}, ErrSyncInProgress
	}
	defer s.mu.Unlock()
	if s.apiKey == "" {
		return SyncResult{}, errors.New("falta LOTERIAS_API_KEY")
	}

	local, err := s.draws.All()
	if err != nil {
		return SyncResult{}, err
	}
	if len(local) == 0 {
		return SyncResult{}, errors.New("importa primero el histórico local")
	}

	from := dateOnly(local[0].DrawDate)
	to := dateOnly(time.Now().UTC())
	result := SyncResult{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")}
	if from.After(to) {
		return result, nil
	}

	remote, err := s.fetchRange(from, to)
	if err != nil {
		return SyncResult{}, err
	}
	existing := make(map[string]bool, len(local))
	for _, draw := range local {
		existing[draw.DrawDate.Format("2006-01-02")] = true
	}
	sort.Slice(remote, func(i, j int) bool { return remote[i].DrawDate < remote[j].DrawDate })
	for _, draw := range remote {
		if existing[draw.DrawDate] || draw.Status != "" && draw.Status != "COMPLETED" {
			continue
		}
		numbers, stars, err := splitRemoteCombination(draw.Combination, draw.ResultData.Stars)
		if err != nil {
			return SyncResult{}, fmt.Errorf("sorteo %s: %w", draw.DrawDate, err)
		}
		_, err = s.draws.Create(validators.DrawInput{
			DrawDate: draw.DrawDate,
			N1:       numbers[0], N2: numbers[1], N3: numbers[2], N4: numbers[3], N5: numbers[4],
			Star1: stars[0], Star2: stars[1],
		})
		if err != nil {
			return SyncResult{}, fmt.Errorf("guardar sorteo %s: %w", draw.DrawDate, err)
		}
		existing[draw.DrawDate] = true
		result.Added++
	}
	return result, nil
}

func (s *SyncService) fetchRange(from time.Time, to time.Time) ([]remoteDraw, error) {
	all := []remoteDraw{}
	for chunkFrom := from; !chunkFrom.After(to); {
		chunkTo := chunkFrom.AddDate(0, 0, 364)
		if chunkTo.After(to) {
			chunkTo = to
		}
		for page := 1; ; page++ {
			endpoint, err := url.Parse(s.baseURL + "/results/euromillones/range")
			if err != nil {
				return nil, err
			}
			query := endpoint.Query()
			query.Set("from", chunkFrom.Format("2006-01-02"))
			query.Set("to", chunkTo.Format("2006-01-02"))
			query.Set("page", fmt.Sprint(page))
			query.Set("limit", "10")
			endpoint.RawQuery = query.Encode()

			request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
			if err != nil {
				return nil, err
			}
			request.Header.Set("X-API-Key", s.apiKey)
			request.Header.Set("Accept", "application/json")
			response, err := s.client.Do(request)
			if err != nil {
				return nil, fmt.Errorf("consultar Loterías API: %w", err)
			}
			body, readErr := io.ReadAll(response.Body)
			response.Body.Close()
			if readErr != nil {
				return nil, readErr
			}
			if response.StatusCode < 200 || response.StatusCode > 299 {
				return nil, fmt.Errorf("Loterías API devolvió HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
			}
			var payload rangeResponse
			if err := json.Unmarshal(body, &payload); err != nil {
				return nil, fmt.Errorf("respuesta inválida de Loterías API: %w", err)
			}
			all = append(all, payload.Data...)
			if !payload.Meta.HasNext {
				break
			}
			if page >= 100 {
				return nil, errors.New("Loterías API devolvió demasiadas páginas")
			}
		}
		chunkFrom = chunkTo.AddDate(0, 0, 1)
	}
	return all, nil
}

func splitRemoteCombination(combination []int, stars []int) ([]int, []int, error) {
	if len(combination) == 7 && len(stars) == 0 {
		stars = combination[5:]
		combination = combination[:5]
	}
	if len(combination) != 5 || len(stars) != 2 {
		return nil, nil, errors.New("combinación incompleta")
	}
	return combination, stars, nil
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
