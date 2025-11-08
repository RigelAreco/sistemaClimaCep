# 🌡️ Sistema de Clima por CEP

Este projeto demonstra um sistema de microsserviços em Go projetado para consultar o clima (temperatura em Celsius, Fahrenheit e Kelvin) a partir de um CEP.

O sistema é composto por dois serviços, implementa validação de entrada e orquestração de APIs externas (ViaCEP e WeatherAPI). Além disso, utiliza **OpenTelemetry (OTEL)** e **Zipkin** para garantir a observabilidade e o tracing distribuído entre as requisições.

## 🏛️ Arquitetura

O ambiente é orquestrado via `docker-compose` e consiste em quatro contêineres principais:

* **`service_a` (Porta: 8080):** O *entrypoint* da aplicação. Recebe o CEP via POST, valida (8 dígitos numéricos) e repassa a requisição para o Serviço B.
* **`service_b` (Porta: 8081):** O serviço de orquestração. Recebe o CEP válido, consulta a API **ViaCEP** para obter a cidade e, em seguida, consulta a **WeatherAPI** para obter a temperatura dessa cidade.
* **`otel-collector`:** Recebe os dados de telemetria (traces) enviados pelo `service_a` e `service_b` e os exporta para o Zipkin.
* **`zipkin` (Porta: 9411):** A interface de usuário que armazena e visualiza os traces, permitindo-nos ver o tempo gasto em cada etapa do processo.

---

## 🚀 Como Rodar o Projeto

Siga os passos abaixo para executar o ambiente de desenvolvimento completo.

### 1. Pré-requisitos

* **Docker** e **Docker Compose** (v2+) instalados.
* **Conta na WeatherAPI:** Você precisará de uma chave de API gratuita.
    * Acesse [https://www.weatherapi.com/](https://www.weatherapi.com/) e crie uma conta.
    * Copie sua chave de API (API Key) do dashboard.

### 2. Configuração (Chave de API)

Este é o passo **mais importante**. O Serviço B precisa da chave para consultar o clima.

1.  Abra o arquivo `docker-compose.yml` na raiz do projeto.
2.  Localize a seção `environment` dentro de `service_b`.
3.  Substitua o valor `YOUR_WEATHER_API_KEY` pela sua chave de API real.

```yaml
  service_b:
    # ...
    environment:
      - OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317
      # 👇 COLE SUA CHAVE AQUI 👇
      - WEATHER_API_KEY=sua_chave_aqui