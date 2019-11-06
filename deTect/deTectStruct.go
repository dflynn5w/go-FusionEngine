package deTect

type deTectMsg struct {
	Id            string    `json:"id,omitempty"`
	MessageType   string    `json:"messageType,omitempty"`
	MessageSource string    `json:"messageSource,omitempty"`
	Session       session   `json:"session"`
	Detection     Detection `json:"detection,omitempty"`
}

type session struct {
	StartDate string `json:"startDate,omitempty"`
	EndDate   string `json:"endDate,omitempty"`
	Date      string `json:"date,omitempty"`
}

type Detection struct {
	Channel   string  `json:"channel,omitempty"`
	Bw        int     `json:"bw,omitempty"`
	Power     float32 `json:"power,omitempty"`
	Device    string  `json:"device,omitempty"`
	StartDate string  `json:"startDate,omitempty"`
	EndDate   string  `json:"endDate,omitempty"`
	Ssid      string  `json:"ssid,omitempty"`
	Bssid     string  `json:"bssid,omitempty"`
	Date      string  `json:"date,omitempty"`
}
