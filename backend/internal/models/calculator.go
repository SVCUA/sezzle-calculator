

type CalculateRequest struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
}

type CalculateResponse struct {
	Resultado float64 `json:"resultado"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}