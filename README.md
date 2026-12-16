# quemepongo-backend

Backend para la aplicación web **QueMePongo**, un servicio que recomienda cómo vestirte en función del pronóstico del clima para una ubicación y horario determinados.

## Flujo de funcionamiento
1. El frontend busca la ubicación y obtiene el pronóstico **directamente desde Open-Meteo** (desde el navegador del usuario). Así cada usuario consume su propio cupo de Open-Meteo, que limita por IP, y el backend no depende de la IP compartida de su hosting.
2. El frontend elige la hora a consultar y envía los datos del clima de esa hora a `POST /recommendation`.
3. El backend aplica las reglas de vestimenta y devuelve la recomendación. El backend **no realiza llamadas a servicios externos**.

---

## Tecnologías
- **Lenguaje:** Go `1.24`
- **Framework HTTP:** [Fiber v2](https://docs.gofiber.io/)
- **Datos meteorológicos:** [Open-Meteo API](https://open-meteo.com/) (consumida por el frontend)

---

## Endpoints de la API

### 1. Obtener recomendación de vestimenta (`POST /recommendation`)
Calcula las prendas recomendadas a partir del clima de una hora puntual.

**Cuerpo (JSON), todos los campos son requeridos:**

| Campo | Tipo | Rango | Campo de Open-Meteo (`hourly`) |
| :--- | :--- | :--- | :--- |
| `time` | string | ej. `2026-11-25T17:00` | `time` |
| `temperature` | number | `-100` a `70` | `temperature_2m` |
| `apparent_temperature` | number | `-100` a `80` | `apparent_temperature` |
| `precipitation_probability` | int | `0` a `100` | `precipitation_probability` |
| `precipitation` | number | `0` a `1000` | `precipitation` |
| `wind_speed` | number | `0` a `500` | `wind_speed_10m` |
| `cloud_cover` | int | `0` a `100` | `cloud_cover` |
| `uv_index` | number | `0` a `30` | `uv_index` |
| `is_day` | int | `0` o `1` | `is_day` |

Si falta un campo, tiene un tipo incorrecto o está fuera de rango, responde `400` con `{"error": "..."}`.

**Ejemplo de request:**
```http
POST /recommendation
Content-Type: application/json

{
  "time": "2026-11-25T17:00",
  "temperature": 31.0,
  "apparent_temperature": 32.0,
  "precipitation_probability": 0,
  "precipitation": 0.0,
  "wind_speed": 10.0,
  "cloud_cover": 10,
  "uv_index": 10.0,
  "is_day": 1
}
```

**Estructura de la respuesta (`200 OK`):**
```go
type Response struct {
	Sunscreen      int            `json:"sunscreen"`       // 0=no, 1=+60min al sol, 2=+30min al sol, 3=+10min al sol
	Glasses        int            `json:"glasses"`         // 0=no, 1=si
	Umbrella       int            `json:"umbrella"`        // 0=no, 1=si
	Hat            int            `json:"hat"`             // 0=no, 1=si
	Jacket         int            `json:"jacket"`          // 0=no, 1=si
	Hoodie         int            `json:"hoodie"`          // 0=no, 1=si
	Tshirt         int            `json:"tshirt"`          // 0=musculosa, 1=manga corta, 2=manga larga
	Pants          int            `json:"pants"`           // 0=corto, 1=largo
	Footwear       int            `json:"footwear"`        // 0=calzado abierto (ojotas), 1=zapatillas, 2=botas
	WeatherSummary WeatherSummary `json:"weather_summary"` // Contexto climático de la hora consultada
}
```

**Ejemplo de respuesta JSON:**
```json
{
  "sunscreen": 2,
  "glasses": 1,
  "umbrella": 0,
  "hat": 1,
  "jacket": 0,
  "hoodie": 0,
  "tshirt": 0,
  "pants": 0,
  "footwear": 0,
  "weather_summary": {
    "time": "2026-11-25T17:00",
    "temperature": 31.0,
    "apparent_temperature": 32.0,
    "precipitation_probability": 0,
    "precipitation": 0.0,
    "wind_speed": 10.0,
    "cloud_cover": 10,
    "uv_index": 10.0,
    "is_day": 1
  }
}
```

---

### 2. Estado del servicio (`GET /health`)
Verifica que el servidor esté activo.

**Respuesta (`200 OK`):**
```json
{
  "status": "ok"
}
```

---

## Condiciones para armar la respuesta

Todas las condiciones de temperatura se evalúan utilizando la **temperatura aparente / sensación térmica** (`apparent_temperature`).

### Determinación de protector solar (`sunscreen`)
- `uv_index < 5`: No es necesario utilizar protector solar (`0`).
- `5 <= uv_index < 9`: Recomendado si se estará más de 60 minutos expuesto al sol (`1`).
- `9 <= uv_index < 14`: Recomendado si se estará más de 30 minutos expuesto al sol (`2`).
- `uv_index >= 14`: Recomendado si se estará más de 10 minutos expuesto al sol (`3`).

### Determinación de anteojos y gorro (`glasses`, `hat`)
- Si es de día (`is_day == 1`) y la nubosidad es del 20% o menor (`cloud_cover <= 20`), se recomienda usar anteojos y gorro (`1`).
- En caso contrario, no es necesario (`0`).

### Determinación de paraguas y campera (`umbrella`, `jacket`)
- **Paraguas:** Si la probabilidad de precipitación es del 70% o mayor (`precipitation_probability >= 70`) y los milímetros de precipitación superan los 4 mm (`precipitation > 4`), se recomienda paraguas (`1`).
- **Campera:** Se recomienda (`1`) si se cumple cualquiera de las siguientes condiciones:
  - Hay condición de paraguas (`precipitation_probability >= 70` y `precipitation > 4`) y la temperatura aparente es `<= 20°C`.
  - La temperatura aparente es `<= 10°C`.
  - La velocidad del viento supera los 20 km/h (`wind_speed > 20`) y la temperatura aparente es `<= 20°C`.

### Determinación de buzo (`hoodie`)
- Se recomienda usar buzo (`1`) si:
  - La temperatura aparente es `<= 23°C`, o
  - La velocidad del viento supera los 20 km/h (`wind_speed > 20`) y la temperatura aparente es `<= 25°C`.
- En caso contrario, no es necesario (`0`).

### Determinación de remera (`tshirt`)
- `apparent_temperature >= 30°C`: Musculosa (`0`).
- `10°C <= apparent_temperature < 30°C`: Remera manga corta (`1`).
- `apparent_temperature < 10°C`: Remera manga larga (`2`).

### Determinación de pantalón (`pants`)
- `apparent_temperature >= 25°C`: Pantalón corto (`0`).
- `apparent_temperature < 25°C`: Pantalón largo (`1`).

### Determinación de calzado (`footwear`)
- `precipitation > 7 mm`: Botas (`2`).
- En caso contrario:
  - Si `apparent_temperature > 30°C` y `precipitation_probability < 20%`: Calzado abierto / ojotas (`0`).
  - En cualquier otro caso: Zapatillas (`1`).

### Resumen de condiciones lógicas

| Artículo | Valor | Condición Lógica |
| :--- | :---: | :--- |
| **Protector solar** | `0 / 1 / 2 / 3` | `< 5` (`0`) \| `5 <= uv < 9` (`1`) \| `9 <= uv < 14` (`2`) \| `uv >= 14` (`3`) |
| **Anteojos** | `1` | `is_day == 1` AND `cloud_cover <= 20` |
| **Gorro** | `1` | `is_day == 1` AND `cloud_cover <= 20` |
| **Paraguas** | `1` | `precipitation_probability >= 70` AND `precipitation > 4` |
| **Campera** | `1` | `(umbrella == 1 AND apparent_temp <= 20)` OR `apparent_temp <= 10` OR `(wind_speed > 20 AND apparent_temp <= 20)` |
| **Buzo** | `1` | `apparent_temp <= 23` OR `(wind_speed > 20 AND apparent_temp <= 25)` |
| **Musculosa** | `0` | `apparent_temp >= 30` |
| **Remera Corta** | `1` | `10 <= apparent_temp < 30` |
| **Remera Larga** | `2` | `apparent_temp < 10` |
| **Pantalón Corto** | `0` | `apparent_temp >= 25` |
| **Pantalón Largo** | `1` | `apparent_temp < 25` |
| **Botas** | `2` | `precipitation > 7` |
| **Calzado Abierto** | `0` | `precipitation <= 7` AND `apparent_temp > 30` AND `precipitation_probability < 20` |
| **Zapatillas** | `1` | `else` (si no corresponde botas ni calzado abierto) |

---

## Ejecución local y Tests

```bash
# Ejecutar tests
go test -v ./...

# Iniciar servidor (por defecto en puerto 3000 o variable de entorno PORT)
go run main.go
```

## Ejecución con Docker

```bash
docker build -t quemepongo-backend .
docker run -p 3000:3000 quemepongo-backend
```
