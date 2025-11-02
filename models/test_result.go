package models

type TestResult struct {
	ID               int64   `json:"id"`
	Ping             int64   `json:"ping"`
	Jitter           int64   `json:"jitter"`
	Upload           float64 `json:"upload"`
	Download         float64 `json:"download"`
	UserID           int64   `json:"userID"`
	GeoID            int64   `json:"geoID"`
	ConnectivityType bool    `json:"connectivityType"`
}
