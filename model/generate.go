package model

type GenerateRequestObject struct {
	Machine     string `json:"machine"`
	Model       string `json:"model"`
	SideAB      string `json:"sideAB"`
	Lane        string `json:"lane"`
	SN          string `json:"sn"`
	LotSize     int    `json:"lotSize"`
	PcsPerBoard int    `json:"pcsPerBoard"`
	Line        string `json:"line"`
}

type Response[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}
