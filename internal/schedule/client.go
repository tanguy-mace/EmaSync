package schedule

import (
	"bytes"
	"context"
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
)

const BaseURL = "https://vecu-etudiant-eleves-2.mines-ales.fr/api/v2"

type LoginResponse struct {
	Name         string   `json:"name"`
	Surname      string   `json:"surname"`
	Roles        []string `json:"roles"`
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
}

type MeResponse struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Surname string   `json:"surname"`
	Email   string   `json:"email"`
	Roles   []string `json:"roles"`
}

type Course struct {
	Date           string `json:"date"`
	Start          string `json:"hd"`
	End            string `json:"hf"`
	Cocle          string `json:"cocle"`
	MatiereID      int    `json:"matiere_id"`
	SeanceID       int    `json:"seance_id"`
	Title          string `json:"cours"`
	Room           string `json:"salle"`
	Professor      string `json:"prof"`
	Promo          string `json:"promo"`
	Group          string `json:"groupe"`
	Remark         string `json:"remarque"`
	TypeCours      string `json:"type_cours"`
	CategorieCours string `json:"categorie_cours"`
}

type cacheEntry struct {
	courses   []Course
	fetchedAt time.Time
}

type Client struct {
	http  *http.Client
	mu    sync.RWMutex
	cache map[string]cacheEntry
}

func NewClient() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 20 * time.Second,
		},
		cache: make(map[string]cacheEntry),
	}
}

func (c *Client) ClearCache() {
	c.mu.Lock()
	c.cache = make(map[string]cacheEntry)
	c.mu.Unlock()
}

func (c *Client) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	payload, _ := json.Marshal(map[string]string{
		"identifiant": email,
		"password":    password,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+"/auth/login", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "EmaSync/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connexion emploi du temps impossible: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(body, resp.StatusCode)
	}
	var out LoginResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("réponse Vecu invalide: %w", err)
	}
	if out.AccessToken == "" {
		return nil, errors.New("jeton d'accès Vecu manquant")
	}
	return &out, nil
}

func (c *Client) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	payload, _ := json.Marshal(map[string]string{
		"refresh_token": refreshToken,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+"/auth/refresh", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "EmaSync/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(body, resp.StatusCode)
	}
	var out LoginResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetMe(ctx context.Context, accessToken string) (*MeResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BaseURL+"/me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "EmaSync/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(body, resp.StatusCode)
	}
	var out MeResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type ErrUnauthorized struct{}

func (ErrUnauthorized) Error() string { return "session emploi du temps expirée" }

func (c *Client) GetProgramme(ctx context.Context, accessToken, start, end string, force bool) ([]Course, error) {
	key := start + "|" + end
	if !force {
		c.mu.RLock()
		ent, ok := c.cache[key]
		c.mu.RUnlock()
		if ok && time.Since(ent.fetchedAt) < 5*time.Minute {
			cp := make([]Course, len(ent.courses))
			copy(cp, ent.courses)
			return cp, nil
		}
	}

	u := fmt.Sprintf("%s/programme?start=%s&end=%s", BaseURL, url.QueryEscape(start), url.QueryEscape(end))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "EmaSync/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erreur réseau EDT: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, ErrUnauthorized{}
	}

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(body, resp.StatusCode)
	}

	var courses []Course
	if err := json.Unmarshal(body, &courses); err != nil {
		return nil, fmt.Errorf("parsing EDT impossible: %w", err)
	}

	for i := range courses {
		courses[i].Title = strings.TrimSpace(courses[i].Title)
		courses[i].Room = strings.TrimSpace(courses[i].Room)
		courses[i].Professor = strings.TrimSpace(courses[i].Professor)
		courses[i].Remark = strings.TrimSpace(courses[i].Remark)
	}

	sort.Slice(courses, func(i, j int) bool {
		if courses[i].Date != courses[j].Date {
			return courses[i].Date < courses[j].Date
		}
		if courses[i].Start != courses[j].Start {
			return courses[i].Start < courses[j].Start
		}
		return courses[i].End < courses[j].End
	})

	c.mu.Lock()
	c.cache[key] = cacheEntry{courses: courses, fetchedAt: time.Now()}
	c.mu.Unlock()

	cp := make([]Course, len(courses))
	copy(cp, courses)
	return cp, nil
}

func parseAPIError(body []byte, status int) error {
	var parsed struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if parsed.Message != "" {
			return errors.New(parsed.Message)
		}
		if parsed.Error != "" {
			return errors.New(parsed.Error)
		}
	}
	return fmt.Errorf("erreur EDT (%d)", status)
}
