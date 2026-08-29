package models

import "time"

// Click — одиночный переход по ссылке.
type Click struct {
	ID              int64     `json:"id"`
	LinkID          int64     `json:"link_id"`
	UserAgent       string    `json:"user_agent"`
	Referrer        string    `json:"referrer"`
	IPAddress       string    `json:"ip_address"`
	Country         string    `json:"country"`
	City            string    `json:"city"`
	DeviceType      string    `json:"device_type"`
	Browser         string    `json:"browser"`
	OperatingSystem string    `json:"operating_system"`
	ClickedAt       time.Time `json:"clicked_at"`
}

// ClickStats — агрегированная статистика по ссылке.
type ClickStats struct {
	TotalClicks     int64           `json:"total_clicks"`
	UniqueClicks    int64           `json:"unique_clicks"`
	ClicksByDay     []DayStats      `json:"by_day"`
	ClicksByCountry []CountryStats  `json:"by_country"`
	ClicksByDevice  []DeviceStats   `json:"by_device"`
	ClicksByBrowser []BrowserStats  `json:"by_browser"`
	TopReferrers    []ReferrerStats `json:"top_referrers"`
}

type DayStats struct {
	Date   string `json:"date"`
	Count  int64  `json:"count"`
	Unique int64  `json:"unique"`
}

type CountryStats struct {
	Country string `json:"country"`
	Count   int64  `json:"count"`
}

type DeviceStats struct {
	Device string `json:"device"`
	Count  int64  `json:"count"`
}

type BrowserStats struct {
	Browser string `json:"browser"`
	Count   int64  `json:"count"`
}

type ReferrerStats struct {
	Referrer string `json:"referrer"`
	Count    int64  `json:"count"`
}
