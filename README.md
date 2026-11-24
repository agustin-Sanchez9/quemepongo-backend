# quemepongo-backend

Backend para la aplicación web **QueMePongo**, un servicio que recomienda cómo vestirte en función del pronóstico del clima para una ubicación y horario determinados.

## Flujo de funcionamiento
1. El usuario busca una ciudad o localidad mediante `GET /locations?q=...` y selecciona una opción de la lista sugerida (o utiliza sus coordenadas actuales).
2. Por defecto, si solo se envían las coordenadas (`latitude` y `longitude`) a `GET /forecast`, se devuelve la recomendación de vestimenta en base al **clima actual** en la zona horaria de esa ubicación.
3. Opcionalmente, el usuario puede especificar `day` (`0` a `6`) y `hour` (`0` a `23`) para consultar la recomendación de un día y hora específicos.

---

## Tecnologías
- **Lenguaje:** Go `1.24`
- **Framework HTTP:** [Fiber v2](https://docs.gofiber.io/)
- **Proveedor Meteorológico y Geocoding:** [Open-Meteo API](https://open-meteo.com/)

---

## Endpoints de la API

### 1. Buscar ubicaciones (`GET /locations`)
Permite buscar ciudades o localidades por nombre para obtener su latitud y longitud.

**Parámetros de Query:**
- `q` (requerido): Texto a buscar (mínimo 2 caracteres).

**Ejemplo de request:**
```http
GET /locations?q=Mar%20del
```

**Ejemplo de respuesta (`200 OK`):**
```json
[
  {
    "name": "Mar del Plata",
    "admin1": "Buenos Aires",
    "country": "Argentina",
    "latitude": -38.00042,
    "longitude": -57.5562
  },
  {
    "name": "Mar del Tuyú",
    "admin1": "Buenos Aires",
    "country": "Argentina",
    "latitude": -36.57863,
    "longitude": -56.68928
  }
]
```

---

### 2. Obtener recomendación de vestimenta (`GET /forecast`)
Calcula las prendas recomendadas y devuelve un resumen meteorológico para la ubicación y hora indicadas.

**Parámetros de Query:**
- `latitude` (requerido): Latitud entre `-90` y `90`.
- `longitude` (requerido): Longitud entre `-180` y `180`.
- `day` (opcional): Día relativo a consultar (`0` = hoy, `1` = mañana, ..., hasta `6`). Por defecto es `0`.
- `hour` (opcional): Hora del día (`0` a `23`). Por defecto toma la hora actual en la zona horaria de la ubicación consultada.

El índice horario sobre los datos del pronóstico se calcula como:
```text
index = 24 * day + hour
```

**Ejemplo de request:**
```http
GET /forecast?latitude=-34.6037&longitude=-58.3816&day=1&hour=17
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

### 3. Estado del servicio (`GET /health`)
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
