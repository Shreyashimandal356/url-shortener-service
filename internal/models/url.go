package models

import "time"

type URL struct {
    ID         int64      `json:"id"`
    Code       string     `json:"code"`
    Original   string     `json:"original_url"`
    CreatedAt  time.Time  `json:"created_at"`
    ExpiresAt  *time.Time `json:"expires_at,omitempty"`
    ClickCount int64      `json:"click_count"`
    LastAccess *time.Time `json:"last_accessed_at,omitempty"`
}

type URLStats struct {
    Code           string     `json:"code"`
    Original       string     `json:"original_url"`
    CreatedAt      time.Time  `json:"created_at"`
    ExpiresAt      *time.Time `json:"expires_at,omitempty"`
    ClickCount     int64      `json:"click_count"`
    UniqueVisitors int64      `json:"unique_visitors"`
    LastAccess     *time.Time `json:"last_accessed_at,omitempty"`
    ShortURL       string     `json:"short_url"`
}
