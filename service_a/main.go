package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// Estrutura para o input do CEP
type CepInput struct {
	Cep string `json:"cep"`
}

// Regex para validar 8 dígitos
var cepRegex = regexp.MustCompile(`^\d{8}$`)

func main() {
	// Inicializa o Tracer
	ctx := context.Background()
	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "localhost:4317" // Default para dev local
	}

	tp, err := initTracer(ctx, "service-a", otelEndpoint)
	if err != nil {
		log.Fatalf("failed to initialize tracer: %v", err)
	}
	defer func() { _ = tp.Shutdown(ctx) }()

	log.Println("Service A running on :8080")

	// Cria um cliente HTTP com instrumentação OTEL automática
	otelClient := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	// Define o handler da rota
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleCEP(w, r, otelClient)
	})

	// Aplica o middleware OTEL no handler do servidor
	http.Handle("/", otelhttp.NewHandler(handler, "HandleCEP"))

	http.ListenAndServe(":8080", nil)
}

func handleCEP(w http.ResponseWriter, r *http.Request, client *http.Client) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input CepInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validação do CEP (8 dígitos, string)
	if !cepRegex.MatchString(input.Cep) {
		http.Error(w, `{"message": "invalid zipcode"}`, http.StatusUnprocessableEntity)
		return
	}

	// Encaminha a requisição para o Serviço B
	serviceBURL := os.Getenv("SERVICE_B_URL")
	if serviceBURL == "" {
		serviceBURL = "http://localhost:8081/weather" // Default
	}

	// Prepara o corpo da requisição para o Serviço B
	bodyBytes, _ := json.Marshal(input)

	// Cria a requisição para o Serviço B, propagando o contexto OTEL
	req, err := http.NewRequestWithContext(r.Context(), "POST", serviceBURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	// O `otelClient` injeta automaticamente os headers de trace (B3, W3C, etc.)
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Retorna a resposta do Serviço B (status e corpo) para o cliente original
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
