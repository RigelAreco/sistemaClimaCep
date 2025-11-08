package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// Estruturas de Input/Output
type CepInput struct {
	Cep string `json:"cep"`
}

type WeatherOutput struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

// Estruturas das APIs externas
type ViaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       bool   `json:"erro"`
}

type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

var cepRegex = regexp.MustCompile(`^\d{8}$`)
var tracer trace.Tracer // Tracer global para este serviço

func main() {
	// Inicializa o Tracer
	ctx := context.Background()
	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "localhost:4317"
	}

	tp, err := initTracer(ctx, "service-b", otelEndpoint)
	if err != nil {
		log.Fatalf("failed to initialize tracer: %v", err)
	}
	defer func() { _ = tp.Shutdown(ctx) }()

	// Obtém o tracer global para uso nos handlers
	tracer = otel.Tracer("service-b-tracer")

	log.Println("Service B running on :8081")

	handler := http.HandlerFunc(handleWeather)

	// Aplica o middleware OTEL no handler do servidor
	http.Handle("/weather", otelhttp.NewHandler(handler, "HandleWeather"))

	http.ListenAndServe(":8081", nil)
}

func handleWeather(w http.ResponseWriter, r *http.Request) {
	// O middleware `otelhttp` já iniciou um span.
	// Podemos obter o contexto atual (que contém o span) a partir da requisição.
	ctx := r.Context()

	var input CepInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validação (redundante, mas boa prática)
	if !cepRegex.MatchString(input.Cep) {
		http.Error(w, `{"message": "invalid zipcode"}`, http.StatusUnprocessableEntity)
		return
	}

	// 1. Buscar Localidade (ViaCEP)
	city, err := getCityFromCEP(ctx, input.Cep)
	if err != nil {
		if err.Error() == "not_found" {
			http.Error(w, `{"message": "can not find zipcode"}`, http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// 2. Buscar Clima (WeatherAPI)
	tempC, err := getWeather(ctx, city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Calcular Temperaturas
	tempF := (tempC * 1.8) + 32
	tempK := tempC + 273

	// 4. Responder
	output := WeatherOutput{
		City:  city,
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(output)
}

// getCityFromCEP usa um span customizado para medir a chamada à ViaCEP
func getCityFromCEP(ctx context.Context, cep string) (string, error) {
	// Inicia um novo span "filho" para esta operação específica
	ctx, span := tracer.Start(ctx, "call-viacep-api")
	defer span.End() // Garante que o span será finalizado

	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport), // Cliente instrumentado
		Timeout:   10 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", "https://viacep.com.br/ws/"+cep+"/json/", nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var viaCEPResp ViaCEPResponse
	if err := json.Unmarshal(body, &viaCEPResp); err != nil {
		return "", err
	}

	// ViaCEP retorna 200 OK mesmo para CEP não encontrado
	if viaCEPResp.Erro {
		return "", fmt.Errorf("not_found")
	}

	return viaCEPResp.Localidade, nil
}

// getWeather usa um span customizado para medir a chamada à WeatherAPI
func getWeather(ctx context.Context, city string) (float64, error) {
	// Inicia um novo span "filho"
	ctx, span := tracer.Start(ctx, "call-weather-api")
	defer span.End()

	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		return 0, fmt.Errorf("WEATHER_API_KEY not set")
	}

	// URL-encode da cidade para evitar problemas com espaços ou acentos
	encodedCity := url.QueryEscape(city)
	url := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no", apiKey, encodedCity)

	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
		Timeout:   10 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var weatherResp WeatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResp); err != nil {
		return 0, err
	}

	return weatherResp.Current.TempC, nil
}
